# PC CONTROL — Windows & Android

Бесплатный личный пульт для Windows с Android через доверенную домашнюю сеть. Без облачного сервера, аккаунта, подписок и прав администратора.

## Скачать PC CONTROL 2.2 QA

- [Скачать полный комплект Windows + Android (ZIP)](https://github.com/hjwbhi21/PC-CONTROL/raw/refs/heads/main/PC-CONTROL-2.2-Windows-Android.zip)
- [Скачать Android APK](https://github.com/hjwbhi21/PC-CONTROL/raw/refs/heads/main/PC-CONTROL-2.2-Android.apk)

В ZIP: Windows x64 EXE, APK, мастер списка приложений, инструкция, исходники и лицензии зависимостей.

## Возможности

- Пульт: CPU, RAM, системная память, диск, батарея, управление звуком, запуск разрешённых программ.
- Удалённый экран: три профиля качества, точный указатель, клик, перетаскивание и ввод текста.
- Сопряжение по QR или вручную: одноразовый код и полный отпечаток TLS-сертификата SHA-256.
- Штатное выключение и перезагрузка с подтверждением и обратным отсчётом.
- Без автоматического повтора устаревших команд. Сервер работает только при явном запуске на ПК.

## Быстрый старт

1. Распакуйте ZIP и запустите PC-CONTROL.exe на собственном Windows-компьютере. Выберите домашнюю сеть.
2. Установите APK на Android 7.0 или новее.
3. Отсканируйте QR-код в приложении и подтвердите подключение.
4. Для каталога программ запустите CONFIGURE-APPS.cmd рядом с EXE до запуска сервера.

[Подробная инструкция на русском](README_RU.txt) · [Исходники Windows](Source/Windows) · [Исходники Android](Source/Android) · [Инструкция сборки](Source/BUILD.txt)

## Безопасность

Используйте только доверенную частную сеть. Не открывайте порт 8443 в интернет, не отключайте защитные функции Windows и не передавайте код сопряжения посторонним. Не поддерживается включение полностью выключенного ПК. Отмена команды питания при полном обрыве связи не гарантируется. APK имеет тестовую подпись; закрытый ключ не распространяется.

**Статус проверки: QA.** 32 набора Go, 91 Java-проверка, 24 сквозных теста с тестовым backend, 2 TLS-рукопожатия и 80 повторных стресс-проверок прошли в облаке. Физический тест Windows/Android ещё не проведён.

## Контрольные суммы SHA-256

- ZIP: `c728e8f665ebb2df787f352253d4d54e47b72a6267b5d082d058703a15ffadcc`
- APK: `c56444cbb46c829ff6345ff42abc7474a61aff9c61f151659bfe89a3ec0290f8`

Сторонние лицензии: [ThirdParty](ThirdParty).

---

**Windows & Android local-only remote control.** The QA bundle includes Windows x64 executable, Android APK, complete source, Russian instructions and dependency notices. Pair over a trusted LAN using the full TLS certificate fingerprint and one-use code. Do not expose port 8443 to the Internet. Device testing is pending.
