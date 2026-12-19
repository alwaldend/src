# Прогноз стоимости поездки на такси

Сервис прогнозирует стоимость поездки по координатам отправления и назначения
и числу пассажиров. FastAPI принимает пакет запросов и возвращает прогнозы в
долларах США. Для ручной проверки доступна веб-форма.

Модель градиентного бустинга обучается на данных Uber. Обучение выделяет
воспроизводимую контрольную выборку и выводит RMSE, MAE и R² по прогнозам на
отложенных поездках. Сервис загружает готовую модель при запуске.

## Структура

| Путь                                                               | Назначение                                         |
| ------------------------------------------------------------------ | -------------------------------------------------- |
| [`src/service/`](src/service/)                                     | API, веб-форма, обучение и запуск через Gunicorn   |
| [`tests/`](tests/)                                                 | Тесты API и обработки данных                       |
| [`ci/`](ci/)                                                       | Команды проверки, сборки, обучения и развёртывания |
| [`.gitlab-ci.yaml`](.gitlab-ci.yaml)                               | Конфигурация пайплайна GitLab                      |
| [`playbook_deploy.yaml`](playbook_deploy.yaml), [`tasks/`](tasks/) | Развёртывание, проверка и откат релиза             |
| [`mlops-module-3.service.j2`](templates/mlops-module-3.service.j2) | Шаблон systemd-юнита                               |
| [`pyproject.toml`](pyproject.toml), [`uv.lock`](uv.lock)           | Конфигурация проекта и фиксированные зависимости   |

## Пайплайн GitLab

- `lint` запускает Flake8, Black и Ruff.
- `test` запускает pytest на синтетических данных. Параллельная задача
  `build` сохраняет архив исходников с `uv.lock` в артефактах GitLab.
- `train` после тестов и сборки скачивает закреплённый CSV из S3, проверяет
  контрольную сумму, обучает модель и публикует её по ключу коммита.
- `deploy` запускается вручную на защищённой ветке после обучения. Ansible
  устанавливает артефакт сборки и модель на ВМ, перезапускает systemd-сервис и
  проверяет его доступность. При неудачной активации CI восстанавливает
  предыдущий установленный релиз, если он есть. Лог Ansible сохраняется в
  артефактах задачи. В логе видны статус юнита `mlops-module-3.service`
  и JSON-ответ на проверочный запрос прогноза.

Зависимости между задачами заданы через `needs`. Настройка ВМ и доступов описана
в [инструкции по развёртыванию](../gitlab/README.md#module-3-deployment).

## Запуск и проверка

Установите uv. Из корня репозитория скачайте датасет, обучите модель и
запустите сервис.

```sh
cd projects/mlops_2026/module_3
mkdir -p out
curl --fail --location --output out/uber.csv.gz \
  https://download.alwaldend.com/third_party/mlops_2026_module_3/releases/e09961cc317d-f2daaa1094d0/uber.csv.gz
uv run --locked --no-dev python -m src.service.train_and_save_model \
  --dataset out/uber.csv.gz --output out/model.pkl
MODULE_3_MODEL_PATH="$PWD/out/model.pkl" MODULE_3_BIND=127.0.0.1:32000 \
  uv run --locked --no-dev python -m src.service.main
```

В другом терминале проверьте состояние, веб-форму и ответ API.

```sh
curl --fail-with-body http://127.0.0.1:32000/
curl --fail-with-body http://127.0.0.1:32000/predict/form/
curl --fail-with-body http://127.0.0.1:32000/api/predict/ \
  --header 'Content-Type: application/json' \
  --data '{"data":[{"pickup_latitude":40.758,"pickup_longitude":-73.9855,"dropoff_latitude":40.7484,"dropoff_longitude":-73.9857,"passenger_count":1}]}'
```

Веб-форма возвращает HTML. В JSON-ответе API поле `predictions` содержит
стоимость каждой поездки в порядке запроса. Пример ответа локального сервиса:

```json
{ "predictions": ["6.88 $"] }
```

Чтобы выполнить проверки CI локально, запустите из корня репозитория:

```sh
cd projects/mlops_2026/module_3
uv run --locked --group dev module-3-ci --job_name lint
uv run --locked --group dev module-3-ci --job_name test
```

## Проверка на ВМ

После успешного развёртывания выполните на ВМ:

```sh
systemctl status mlops-module-3.service --no-pager
sudo journalctl --unit mlops-module-3.service --lines 30 --no-pager
curl --fail-with-body http://127.0.0.1:32000/
```

Для проверки API выполните на ВМ тот же запрос к `/api/predict/`.
Сервис слушает порт 32000 на loopback-интерфейсе.

## Результаты развёртывания

Чтобы получить снимки экрана, выполните `bazel build //projects/mlops_2026/module_3:evidence`
из корня репозитория. Файлы появятся в `bazel-bin/projects/mlops_2026/module_3/evidence/`.

В [пайплайне #12023](https://mlops-rc.gitlab.yandexcloud.net/s15321401/module_3/-/pipelines/12023)
для коммита `f6a51c562` успешно завершились все пять задач в стадии `jobs`.
Задача `test` прошла 9 тестов, а `train` опубликовала модель с метриками
RMSE 4.842, MAE 2.411 и R² 0.762 на контрольной выборке.

Все пять задач пайплайна #12023 завершились успешно — `gitlab-pipeline-12023.png`

Лог train #72342 с метриками и публикацией модели — `gitlab-train-72342.png`

В [логе deploy #72343](https://mlops-rc.gitlab.yandexcloud.net/s15321401/module_3/-/jobs/72343)
видны статус юнита, повторная проверка готовности и ответ API. Проверка
прошла со второй попытки, Ansible завершился без ошибок и сохранил лог
в артефактах задачи.

Лог deploy #72343 со статусом юнита и ответом API — `gitlab-deploy-72343.png`

Вывод `systemctl status` и `journalctl` для активного релиза #12023 на ВМ.

Работающий systemd-сервис и журнал запуска — `vm-systemd.png`

JSON-ответ на запрос к API на той же ВМ.

Запрос curl к API и ответ с прогнозом — `vm-prediction.png`
