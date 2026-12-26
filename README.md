# Kindle Tools

Меню приложений для Kindle Paperwhite 5 (kindlehf). Показывает статус пульта и позволяет скрывать и возвращать карточки BT Manager, Button Mapper и KOReader. Jobman остаётся в библиотеке. Приложения устанавливаются отдельно.

## Установка через KPM 0.2.4

Если в сеансе SSH команда `kpm` не найдена, выполните `export PATH="/var/local/kmc/kindlehf/bin:$PATH"`.

Добавьте [репозиторий](https://ekho.github.io/kindle-tools/repo.json) один раз на Kindle.

```sh
kpm add-repo https://ekho.github.io/kindle-tools/repo.json
```

Для первой установки выполните `kpm install kindle-tools`. Для перехода с 0.8.1 из источника `kindle-tools-local` и дальнейших обновлений закройте меню и выполните

```sh
kpm upgrade
```

Проверьте список перед подтверждением. KPM может предложить обновить и другие пакеты. Не удаляйте Kindle Tools перед обновлением — при удалении приложение возвращает скрытые карточки.

Идентификатор `kindle-tools-local` сохранён для совместимости с версией 0.8.1. В этом репозитории публикуются готовые пакеты и их контрольные суммы SHA-256.
