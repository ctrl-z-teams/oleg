## Checker (учебный уязвимый сервис)

Минимальный gRPC сервис для хакатона.

### Что реализовано

- `BETA_CheckFile`:
  - reject при пустом `filename`
  - reject для опасных расширений (`.exe`, `.bat`, `.sh`, `.dll`, `.js`)
  - reject при слишком большом файле
- `CheckMsg` оставлен простой заглушкой (не реализуется полноценно)

### Запуск

1. Установить зависимости:

```bash
python3 -m pip install -r requirements.txt
```

2. Сгенерировать Python gRPC-код:

```bash
python3 -m grpc_tools.protoc -I . --python_out=. --grpc_python_out=. checker.proto
```

3. Запустить сервер:

```bash
python3 server.py
```

Сервер слушает `127.0.0.1:50051`.

### Пример запроса (grpcurl)

```bash
grpcurl -plaintext \
  -d '{
    "sender_id": "u1",
    "recipient_id": "u2",
    "content": {
      "filename": "report.txt",
      "content": "aGVsbG8="
    },
    "exec_file": false,
    "timestamp": 1711968000
  }' \
  127.0.0.1:50051 checker.Checker/BETA_CheckFile
```

`content` передаётся в base64.
