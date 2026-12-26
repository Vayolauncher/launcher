Unicode true
RequestExecutionLevel user
ManifestDPIAware true
!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "FileFunc.nsh"
!include "x64.nsh"
!include "WinVer.nsh"
!define VERSION "0.4.1"
!define APP "Vayolaunch"
!define BIN "..\Vayolaunch"
Name "Vayolaunch 0.4.1"
Caption "Установка Vayolaunch"
BrandingText "Vayolaunch  •  0.4.1 Alpha"
!ifdef WEB
OutFile "..\Vayolaunch-Web-Setup-0.4.1.exe"
!define RUNTIMEINFO "Мастер автоматически скачает Java с серверов Eclipse Adoptium на GitHub (192 МБ). Потребуется интернет."
!else
OutFile "..\Vayolaunch-Setup-0.4.1.exe"
!define RUNTIMEINFO "Java 8, 17, 21 и 25 уже в комплекте. Отдельная установка Java не нужна."
!endif
SetCompressor lzma
SetCompressorDictSize 16
CRCCheck force
InstallDir "$LOCALAPPDATA\Vayolaunch"
ShowInstDetails show
ShowUninstDetails show
VIProductVersion "0.4.1.0"
VIAddVersionKey /LANG=1049 "ProductName" "Vayolaunch"
VIAddVersionKey /LANG=1049 "ProductVersion" "0.4.1"
VIAddVersionKey /LANG=1049 "FileVersion" "0.4.1.0"
VIAddVersionKey /LANG=1049 "FileDescription" "Установщик Vayolaunch для Windows x64"
VIAddVersionKey /LANG=1049 "LegalCopyright" "Vayolaunch • 2026"
!define MUI_ICON "..\src\icon.ico"
!define MUI_UNICON "..\src\icon.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "banner.bmp"
!define MUI_UNWELCOMEFINISHPAGE_BITMAP "banner.bmp"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "Установка Vayolaunch"
!define MUI_WELCOMEPAGE_TEXT "Лаунчер для Minecraft Java Edition$\r$\nВерсия 0.4.1 Alpha  •  Windows x64$\r$\n$\r$\n${RUNTIMEINFO}$\r$\n$\r$\nВыбери папку с запасом места под игру и моды. Если обновляешь лаунчер, закрой его и игру. Миры и профили останутся в папке VayolaunchData.$\r$\n$\r$\nПри первом запуске каждой версии файлы игры загружаются через интернет."
!insertmacro MUI_PAGE_WELCOME
!define MUI_DIRECTORYPAGE_TEXT_TOP "Выбери папку Vayolaunch. В ней будут храниться лаунчер, Java, миры и моды. Можно выбрать другой диск. Для обновления укажи существующую папку Vayolaunch."
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE CheckDirectory
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_TITLE "Vayolaunch установлен"
!define MUI_FINISHPAGE_TEXT "Всё готово. Выбери версию Minecraft и введи свой игровой ник. Чтобы сыграть вместе, открой раздел «Друзья»."
!define MUI_FINISHPAGE_RUN "$INSTDIR\Vayolaunch.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Запустить Vayolaunch"
!define MUI_FINISHPAGE_SHOWREADME
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Создать ярлык на рабочем столе"
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION Shortcut
!define MUI_FINISHPAGE_SHOWREADME_NOTCHECKED
!insertmacro MUI_PAGE_FINISH
!define MUI_UNCONFIRMPAGE_TEXT_TOP "Мастер удалит файлы Vayolaunch и архивы Java. Папка VayolaunchData с мирами, настройками, модами и игровым кэшем останется на диске. Перед удалением закрой игру и лаунчер."
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Russian"

Function .onInit
  ${IfNot} ${RunningX64}
  ${OrIfNot} ${AtLeastWin10}
    MessageBox MB_ICONSTOP "Нужна Windows 10 или 11 x64."
    Abort
  ${EndIf}
  IfSilent 0 +2
    Abort
  StrCpy $1 "DEFGHIJKLMNOPQRSTUVWXYZ"
  StrCpy $2 0
  nextDrive:
    StrCpy $3 $1 1 $2
    StrCmp $3 "" doneDrive
    StrCpy $4 "$3:\"
    System::Call 'kernel32::GetDriveTypeW(w r4)i.r5'
    StrCmp $5 3 fixedDrive
    IntOp $2 $2 + 1
    Goto nextDrive
  fixedDrive:
    StrCpy $INSTDIR "$4Games\Vayolaunch"
  doneDrive:
FunctionEnd

!macro CheckClosed
  IfFileExists "$INSTDIR\VayolaunchData\.lock" 0 closed
  ClearErrors
  FileOpen $0 "$INSTDIR\VayolaunchData\.lock" r
  IfErrors locked
  FileClose $0
  Goto closed
  locked:
  MessageBox MB_ICONEXCLAMATION "Закрой игру и Vayolaunch и повтори попытку."
  Abort
  closed:
!macroend

Function CheckDirectory
  ${GetRoot} "$INSTDIR" $0
  StrCmp $0 "" reject
  StrCmp $0 "$INSTDIR" reject
  StrCmp "$0\" "$INSTDIR" reject
  StrLen $1 $INSTDIR
  IntCmp $1 110 reject +1 reject
  StrCpy $1 "$INSTDIR" 2
  StrCmp $1 "C:" 0 pathok
  MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 "Выбран диск C. Установить сюда лаунчер, Java и игровые файлы?" IDYES pathok
  Abort
  reject:
  MessageBox MB_ICONEXCLAMATION "Выбери отдельную папку с коротким путём, например D:\Games\Vayolaunch."
  Abort
  pathok:
  IfFileExists "$INSTDIR\Vayolaunch.exe" existing
  IfFileExists "$INSTDIR\.vayolaunch-setup" existing
  IfFileExists "$INSTDIR\*.*" 0 ready
  FindFirst $0 $1 "$INSTDIR\*.*"
  checknext:
    StrCmp $1 "" empty
    StrCmp $1 "." skip
    StrCmp $1 ".." skip
    StrCmp $1 "VayolaunchData" skip
    FindClose $0
    MessageBox MB_ICONEXCLAMATION "Эта папка занята. Выбери пустую папку или папку с Vayolaunch.exe."
    Abort
    skip:
    FindNext $0 $1
    Goto checknext
  empty:
  FindClose $0
  Goto ready
  existing:
  !insertmacro CheckClosed
  IfFileExists "$INSTDIR\Vayolaunch.exe" 0 ready
  MessageBox MB_YESNO|MB_ICONQUESTION "Обновить файлы программы в выбранной папке? Профили и миры останутся на месте." IDYES ready
  Abort
  ready:
FunctionEnd

Function Shortcut
  SetOutPath "$INSTDIR"
  CreateShortcut "$DESKTOP\Vayolaunch.lnk" "$INSTDIR\Vayolaunch.exe"
FunctionEnd

Section "Vayolaunch"
  SetOutPath "$INSTDIR"
  ClearErrors
  FileOpen $0 "$INSTDIR\.vayolaunch-setup" w
  IfErrors denied
  FileWrite $0 "Vayolaunch 0.4.1"
  FileClose $0
  Goto begin
  denied:
  MessageBox MB_ICONSTOP "Нет доступа к папке. Выбери папку с правами записи."
  Abort
  begin:
  SetOutPath "$INSTDIR\runtime"
  !ifdef WEB
    AddSize 187260
    InitPluginsDir
    File /oname=$PLUGINSDIR\temurin.exe "temurin.exe"
    retryJava:
    DetailPrint "Загрузка и проверка Java. Это может занять несколько минут…"
    nsExec::ExecToLog '"$PLUGINSDIR\temurin.exe" "$INSTDIR\runtime"'
    Pop $0
    StrCmp $0 "0" javaok
    MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "Не удалось получить или проверить Java. Проверь интернет, доступ к GitHub и свободное место. Можно воспользоваться полным установщиком." IDRETRY retryJava
    Abort
    javaok:
  !else
    SetCompress off
    File "${BIN}\runtime\*.zip"
    SetCompress auto
  !endif
  SetOutPath "$INSTDIR\sources"
  File /r "${BIN}\sources\*.*"
  SetOutPath "$INSTDIR"
  File "${BIN}\START-RU.txt"
  File "${BIN}\SHA256.txt"
  File "${BIN}\Vayolaunch.exe"
  WriteUninstaller "$INSTDIR\Uninstall-Vayolaunch.exe"
SectionEnd

Section "Uninstall"
  IfFileExists "$INSTDIR\.vayolaunch-setup" +2
    Abort
  !insertmacro CheckClosed
  !include "remove-files.nsh"
  Delete "$INSTDIR\.vayolaunch-setup"
  Delete "$INSTDIR\Uninstall-Vayolaunch.exe"
  RMDir "$INSTDIR"
SectionEnd
