# ConvertGo

ConvertGo переводит RUB в USD или EUR и обратно прямо в терминале. При каждом расчёте программа запрашивает курс у [ExchangeRate-API](https://www.exchangerate-api.com) и показывает время его обновления. Для расчёта нужен интернет.

## Пример работы

Запустите `convert-go`. Чтобы перевести 5000 RUB в USD, введите `1` и нажмите Enter. Затем введите `5000` и снова нажмите Enter.

```text
$ convert-go
Welcome to ConvertGo!

What would you like to convert?
  1. RUB → USD
  2. USD → RUB
  3. RUB → EUR
  4. EUR → RUB
  0. Exit
Choose an option (0-4): 1
========================================================
Enter the amount in RUB: 5000
========================================================
5000 RUB = 60.09 USD
Rate updated: 15.12.2026 00:02 UTC
Source: ExchangeRate-API (https://www.exchangerate-api.com)
========================================================
```

## Установка

### 1. Проверьте версию Go

Откройте терминал или PowerShell и выполните `go version`. Если установлен **Go 1.22 или новее**, переходите к шагу 2.

Если Go нет, выполните команду для своей системы.

| Система | Команда установки Go |
| --- | --- |
| Ubuntu или Debian | `sudo apt update && sudo apt install golang-go` |
| Fedora | `sudo dnf install golang` |
| macOS с Homebrew | `brew install go` |
| Windows с WinGet | `winget install --id GoLang.Go --exact` |

Откройте новое окно терминала и снова выполните `go version`. Если пакетный менеджер недоступен или версия ниже 1.22, воспользуйтесь [официальной инструкцией Go](https://go.dev/doc/install).

### 2. Установите ConvertGo

В любой папке выполните без `sudo`:

```sh
go install github.com/sl1dan3/convert-go@latest
```

Введите `convert-go`. Если появилось меню, установка завершена.

Если терминал не находит команду, добавьте каталог программ Go в `PATH`. При стандартных настройках выполните одну из команд ниже или измените пользовательскую переменную `Path` в Windows.

| Система и оболочка | Как добавить каталог |
| --- | --- |
| Linux с Bash | `echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.bashrc` |
| macOS или Linux с zsh | `echo 'export PATH="$HOME/go/bin:$PATH"' >> ~/.zshrc` |
| Windows | В настройках переменных среды пользователя выберите `Path` → «Изменить» → «Создать» и добавьте `%USERPROFILE%\go\bin`. |

Откройте новое окно терминала и снова введите `convert-go`.
