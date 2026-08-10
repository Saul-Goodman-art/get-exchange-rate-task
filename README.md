USDT Rate gRPC Service.

Приложение предоставляет gRPC‑методы для получения курса BTCUSDT, сохранения результата в PostgreSQL и проверки состояния сервиса.
Курс берётся с биржи Binance (вместо недоступной Grinex).
Сервис отдает курс BTCUSDT, так как на этой бирже нет пары usdt/euro, usdt/rub.

---------------------------------

Для запуска сервиса:

   локально (без телеметрии, мониторинга - просто сервис и бд):

      $ git clone ...
      
      $ cd <project-directory>
      
      $ cd .\deployments\
      
      $ docker-compose up postgres
      
      $ make run

   в контейнерах докер (вместе с телеметрией, мониторингом):

      $ git clone ...
      
      $ cd <project-directory>
      
      $ make docker-down
      
      $ make docker-up

---------------------------------

Все параметры подключения к БД могут быть заданы также через флаги запуска, пример:

      $ make docker-down
      
      $ cd .\deployments\
      
      $ docker-compose up -d postgres
      
      $ cd ..
      
      $ .\bin\app.exe -db-host=localhost -db-port=5432 -db-user=postgres -db-password=postgres -db-name=usdt_rates -grpc-port=":50051" -migration-path="./migrations" -log-level=info


Список доступных флагов:

       Flag	            Description
      
      -db-host	        PostgreSQL host
      
      -db-port	        PostgreSQL port
      
      -db-user	        PostgreSQL user
      
      -db-password          PostgreSQL password
      
      -db-name	         Database name
      
      -grpc-port	        gRPC port
      
      -migration-path	   Path to migrations
      
      -log-level	       Logging level

--------------------------------
PROMETHEUS-GRAFANA
(Нужно, чтобы было сделано хотя бы 10 запросов к бирже)

1. Чтобы посмотреть дашборды с метриками:

   Перейдите по http://localhost:3000/dashboards → откроется страница авторизации→
   логин: admin, пароль: admin → графана попросит задать свой пароль →
   откроется страница дашбордов -> выберите дашборд "USDT Rate Service"

2. Проверьте, что Prometheus видит приложение:

   Откройте Prometheus UI: http://localhost:9090
   Перейдите в Status → Targets health
   Должен быть target usdt-rate-app со статусом UP (зеленый).


---------------------------------
ПРОСМОТР ТРЕЙСИНГА

Чтобы посмотреть трейсы (OpenTelemetry + Jaeger UI):

Перейдите по http://localhost:16686 → выберите Service: usdt-rate→
выберите количесвто результатов и нажмтие "Find Traces"

