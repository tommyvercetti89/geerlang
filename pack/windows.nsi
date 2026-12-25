; The Windows installer of Geer. pack/main.go calls makensis with:
;   VERSION  like 0.4.0        FILES  the folder that pack put together
;   OUT      the setup.exe     IDE    only defined when Multi IDE comes along
;   LISTS    a file with one Delete line for every lesson and example
;
; It installs for the current user only, so it never needs admin rights.
; Everything it deletes is named one by one or lies in "engine", which only Geer fills.

Unicode true
ManifestDPIAware true
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetCompressorDictSize 64

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "Sections.nsh"
!include "WinVer.nsh"
!include "x64.nsh"

!define UNINSTALL "Software\Microsoft\Windows\CurrentVersion\Uninstall\Geer"

Name "Geer ${VERSION}"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\Geer"
InstallDirRegKey HKCU "Software\Geer" "Folder"
BrandingText "Geer ${VERSION}"
ShowInstDetails nevershow
ShowUninstDetails nevershow

!define MUI_ICON "geer.ico"
!define MUI_UNICON "geer.ico"
!define MUI_WELCOMEFINISHPAGE_BITMAP "side.bmp"
!define MUI_UNWELCOMEFINISHPAGE_BITMAP "side.bmp"
!define MUI_HEADERIMAGE
!define MUI_HEADERIMAGE_RIGHT
!define MUI_HEADERIMAGE_BITMAP "head.bmp"
!define MUI_ABORTWARNING
!define MUI_COMPONENTSPAGE_SMALLDESC ; leaves the whole width to the names of the parts
!define MUI_FINISHPAGE_TEXT_LARGE

!define MUI_WELCOMEPAGE_TITLE "$(welcome_title)"
!define MUI_WELCOMEPAGE_TEXT "$(welcome_text)"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!define MUI_PAGE_CUSTOMFUNCTION_LEAVE check_folder
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_TITLE "$(finish_title)"
!define MUI_FINISHPAGE_TEXT "$(finish_text)"
!ifdef IDE
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "$(finish_run)"
!define MUI_FINISHPAGE_RUN_FUNCTION open_ide
!define MUI_PAGE_CUSTOMFUNCTION_SHOW hide_run
!endif
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Turkish"

LangString welcome_title ${LANG_ENGLISH} "Welcome to Geer ${VERSION}"
LangString welcome_title ${LANG_TURKISH} "Geer ${VERSION} kurulumuna hoş geldin"
LangString welcome_text ${LANG_ENGLISH} "Geer is a small language that is pleasant to write by hand.$\r$\n$\r$\nEverything it needs comes along, so it works without a network and without other programs. It is installed for you only and needs no admin rights.$\r$\n$\r$\nClick Next to continue."
LangString welcome_text ${LANG_TURKISH} "Geer, elle yazması keyifli küçük bir programlama dili.$\r$\n$\r$\nİhtiyacı olan her şey yanında geliyor. İnternet ya da başka bir program gerekmiyor. Sadece senin hesabına kurulur, yönetici izni istemez.$\r$\n$\r$\nDevam etmek için İleri'ye tıkla."
LangString finish_title ${LANG_ENGLISH} "Geer is ready"
LangString finish_title ${LANG_TURKISH} "Geer hazır"
LangString finish_text ${LANG_ENGLISH} "Open a new terminal and type: geer version$\r$\nTerminals that are already open don't know Geer yet.$\r$\n$\r$\nLessons and examples are in:$\r$\n$INSTDIR"
LangString finish_text ${LANG_TURKISH} "Yeni bir terminal aç ve şunu yaz: geer version$\r$\nŞu an açık olan terminaller Geer'i henüz tanımaz.$\r$\n$\r$\nDersler ve örnekler burada:$\r$\n$INSTDIR"
LangString finish_run ${LANG_ENGLISH} "Open the first example in Multi IDE"
LangString finish_run ${LANG_TURKISH} "İlk örneği Multi IDE'de aç"

LangString part_geer ${LANG_ENGLISH} "Geer"
LangString part_geer ${LANG_TURKISH} "Geer"
LangString part_ide ${LANG_ENGLISH} "Multi IDE"
LangString part_ide ${LANG_TURKISH} "Multi IDE"
LangString part_path ${LANG_ENGLISH} "Use geer in every terminal (PATH)"
LangString part_path ${LANG_TURKISH} "geer komutu her terminalde çalışsın (PATH)"
LangString part_files ${LANG_ENGLISH} "Recognise .geer files"
LangString part_files ${LANG_TURKISH} ".geer dosyalarını tanı"
LangString part_warm ${LANG_ENGLISH} "Try it now, for a quick first start"
LangString part_warm ${LANG_TURKISH} "Şimdi dene, ilk açılış hızlı olsun"

LangString about_geer ${LANG_ENGLISH} "The language, the Go it uses to make programs, lessons and examples."
LangString about_geer ${LANG_TURKISH} "Dilin kendisi, program üretirken kullandığı Go, dersler ve örnekler."
LangString about_ide ${LANG_ENGLISH} "A light, offline editor that runs, checks and builds Geer programs."
LangString about_ide ${LANG_TURKISH} "Geer programlarını çalıştıran, denetleyen ve derleyen hafif, çevrimdışı editör."
LangString about_path ${LANG_ENGLISH} "Adds Geer's folder to your own PATH. Your other entries stay as they are."
LangString about_path ${LANG_TURKISH} "Geer'in klasörünü senin PATH'ine ekler. Oradaki diğer kayıtlara dokunmaz."
LangString about_files ${LANG_ENGLISH} "Gives .geer files their icon. A double click opens them, a right click can run them."
LangString about_files ${LANG_TURKISH} ".geer dosyalarına simgesini verir. Çift tık açar, sağ tıkla çalıştırabilirsin."
LangString about_warm ${LANG_ENGLISH} "Compiles Geer's engine once and runs a test program. Takes about a minute on older computers."
LangString about_warm ${LANG_TURKISH} "Geer'in motorunu bir kez derler ve bir deneme programı çalıştırır. Eski bilgisayarlarda bir dakika kadar sürer."

LangString doing_warm ${LANG_ENGLISH} "Trying Geer out. This can take a minute..."
LangString doing_warm ${LANG_TURKISH} "Geer deneniyor. Bir dakika kadar sürebilir..."
LangString warm_failed ${LANG_ENGLISH} "Geer is installed, but its test program didn't run.$\r$\nOpen a new terminal and type geer doctor to see why."
LangString warm_failed ${LANG_TURKISH} "Geer kuruldu ama deneme programı çalışmadı.$\r$\nNedenini görmek için yeni bir terminal açıp geer doctor yaz."
LangString path_failed ${LANG_ENGLISH} "I couldn't add Geer to your PATH. Everything else is ready.$\r$\nThe folder to add by hand: $INSTDIR\bin"
LangString path_failed ${LANG_TURKISH} "Geer'i PATH'e ekleyemedim. Gerisi hazır.$\r$\nElle eklemen gereken klasör: $INSTDIR\bin"
LangString folder_taken ${LANG_ENGLISH} "This folder already holds something else.$\r$\nPick an empty one for Geer."
LangString folder_taken ${LANG_TURKISH} "Bu klasörde başka şeyler var.$\r$\nGeer için boş bir klasör seç."
LangString too_old ${LANG_ENGLISH} "Geer needs a 64-bit Windows 10 or newer."
LangString too_old ${LANG_TURKISH} "Geer için 64 bit Windows 10 ya da daha yenisi gerekiyor."
LangString file_kind ${LANG_ENGLISH} "Geer program"
LangString file_kind ${LANG_TURKISH} "Geer programı"
LangString verb_run ${LANG_ENGLISH} "Run with Geer"
LangString verb_run ${LANG_TURKISH} "Geer ile çalıştır"
LangString un_text ${LANG_ENGLISH} "Geer will be removed. Files you added yourself stay. Changes to the examples that came with Geer are lost."
LangString un_text ${LANG_TURKISH} "Geer kaldırılacak. Kendi eklediğin dosyalar kalır. Geer ile gelen örneklerde yaptığın değişiklikler silinir."

!macro ours yes no
    ; Jumps to "yes" when $INSTDIR holds a Geer that this installer made.
    IfFileExists "$INSTDIR\engine\bin\go.exe" 0 ${no}
    IfFileExists "$INSTDIR\bin\geer.exe" ${yes} ${no}
!macroend

Section "$(part_geer)" sec_geer
    SectionIn RO
    !insertmacro ours old fresh
    old:
        RMDir /r "$INSTDIR\engine" ; files of an older Go would confuse the new one
    fresh:
    ClearErrors
    SetOutPath "$INSTDIR"
    File "geer.ico"
    SetOutPath "$INSTDIR\bin"
    File "${FILES}\bin\geer.exe"
    SetOutPath "$INSTDIR\engine"
    File /r "${FILES}\engine\*.*"
    SetOutPath "$INSTDIR\docs"
    File "${FILES}\docs\*.*"
    SetOutPath "$INSTDIR\examples"
    SetOverwrite off ; an example may have been changed by its reader
    File "${FILES}\examples\*.*"
    SetOverwrite on
    SetOutPath "$INSTDIR"

    WriteUninstaller "$INSTDIR\uninstall.exe"
    WriteRegStr HKCU "Software\Geer" "Folder" "$INSTDIR"
    WriteRegStr HKCU "${UNINSTALL}" "DisplayName" "Geer ${VERSION}"
    WriteRegStr HKCU "${UNINSTALL}" "DisplayVersion" "${VERSION}"
    WriteRegStr HKCU "${UNINSTALL}" "DisplayIcon" "$INSTDIR\geer.ico"
    WriteRegStr HKCU "${UNINSTALL}" "Publisher" "Geer"
    WriteRegStr HKCU "${UNINSTALL}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "${UNINSTALL}" "UninstallString" '"$INSTDIR\uninstall.exe"'
    WriteRegStr HKCU "${UNINSTALL}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
    WriteRegDWORD HKCU "${UNINSTALL}" "NoModify" 1
    WriteRegDWORD HKCU "${UNINSTALL}" "NoRepair" 1
    SectionGetSize ${sec_geer} $0
    WriteRegDWORD HKCU "${UNINSTALL}" "EstimatedSize" $0

    ; Messages follow the language of this window, unless a choice was made before.
    ${If} $LANGUAGE == ${LANG_TURKISH}
    ${AndIfNot} ${FileExists} "$APPDATA\geer\lang"
        nsExec::Exec '"$INSTDIR\bin\geer.exe" lang tr'
        Pop $0
    ${EndIf}
SectionEnd

!ifdef IDE
Section "$(part_ide)" sec_ide
    SetOutPath "$INSTDIR\ide"
    File "${FILES}\ide\multi-ide.exe"
    SetOutPath "$INSTDIR\examples" ; where the shortcut starts
    CreateShortcut "$SMPROGRAMS\Multi IDE (Geer).lnk" "$INSTDIR\ide\multi-ide.exe"
    SetOutPath "$INSTDIR"
SectionEnd
!endif

Section "$(part_path)" sec_path
    nsExec::Exec '"$INSTDIR\bin\geer.exe" path add'
    Pop $0
    ${If} $0 != 0
        MessageBox MB_ICONEXCLAMATION "$(path_failed)" /SD IDOK
    ${EndIf}
SectionEnd

Section "$(part_files)" sec_files
    WriteRegStr HKCU "Software\Classes\.geer" "" "Geer.Program"
    WriteRegStr HKCU "Software\Classes\Geer.Program" "" "$(file_kind)"
    WriteRegStr HKCU "Software\Classes\Geer.Program\DefaultIcon" "" "$INSTDIR\geer.ico"
    WriteRegStr HKCU "Software\Classes\Geer.Program\shell\run" "" "$(verb_run)"
    WriteRegStr HKCU "Software\Classes\Geer.Program\shell\run\command" "" '"$SYSDIR\cmd.exe" /c ""$INSTDIR\bin\geer.exe" run "%1" & pause"'
    ; Without an editor a double click runs the program, like Python does.
    WriteRegStr HKCU "Software\Classes\Geer.Program\shell" "" "run"
    DeleteRegKey HKCU "Software\Classes\Geer.Program\shell\open"
!ifdef IDE
    ${If} ${SectionIsSelected} ${sec_ide}
        WriteRegStr HKCU "Software\Classes\Geer.Program\shell" "" "open"
        WriteRegStr HKCU "Software\Classes\Geer.Program\shell\open\command" "" '"$INSTDIR\ide\multi-ide.exe" "%1"'
    ${EndIf}
!endif
    System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'
SectionEnd

Section "$(part_warm)" sec_warm
    DetailPrint "$(doing_warm)"
    nsExec::Exec '"$INSTDIR\bin\geer.exe" doctor'
    Pop $0
    ${If} $0 != 0
        MessageBox MB_ICONEXCLAMATION "$(warm_failed)" /SD IDOK
    ${EndIf}
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
    !insertmacro MUI_DESCRIPTION_TEXT ${sec_geer} "$(about_geer)"
!ifdef IDE
    !insertmacro MUI_DESCRIPTION_TEXT ${sec_ide} "$(about_ide)"
!endif
    !insertmacro MUI_DESCRIPTION_TEXT ${sec_path} "$(about_path)"
    !insertmacro MUI_DESCRIPTION_TEXT ${sec_files} "$(about_files)"
    !insertmacro MUI_DESCRIPTION_TEXT ${sec_warm} "$(about_warm)"
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Function .onInit
    ${IfNot} ${RunningX64}
    ${OrIfNot} ${AtLeastWin10}
        MessageBox MB_ICONSTOP "$(too_old)" /SD IDOK
        SetErrorLevel 2
        Quit
    ${EndIf}
FunctionEnd

; Geer fills folders called bin and engine. Those of another program must stay alone.
Function check_folder
    !insertmacro ours good other
    other:
        IfFileExists "$INSTDIR\engine\*.*" taken
        IfFileExists "$INSTDIR\bin\*.*" taken good
    taken:
        MessageBox MB_ICONEXCLAMATION "$(folder_taken)"
        Abort
    good:
FunctionEnd

!ifdef IDE
Function open_ide
    SetOutPath "$INSTDIR\examples"
    Exec '"$INSTDIR\ide\multi-ide.exe" "$INSTDIR\examples\guess.geer"'
FunctionEnd

Function hide_run
    ${IfNot} ${SectionIsSelected} ${sec_ide}
        SendMessage $mui.FinishPage.Run ${BM_SETCHECK} ${BST_UNCHECKED} 0
        ShowWindow $mui.FinishPage.Run ${SW_HIDE}
    ${EndIf}
FunctionEnd
!endif

UninstallText "$(un_text)"

Section "Uninstall"
    ; uninstall.exe always runs with $INSTDIR as its own folder. Without a Geer in it, stop.
    !insertmacro ours go_on nothing
    nothing:
        MessageBox MB_ICONSTOP "Geer?" /SD IDOK
        Abort
    go_on:
    nsExec::Exec '"$INSTDIR\bin\geer.exe" path remove'
    Pop $0

    RMDir /r "$INSTDIR\engine"
    Delete "$INSTDIR\bin\geer.exe"
    Delete "$INSTDIR\ide\multi-ide.exe"
    Delete "$INSTDIR\geer.ico"
    !include "${LISTS}"
    Delete "$INSTDIR\uninstall.exe"
    RMDir "$INSTDIR\bin"
    RMDir "$INSTDIR\ide"
    RMDir "$INSTDIR\docs"
    RMDir "$INSTDIR\examples"
    RMDir "$INSTDIR" ; stays when something of the user's is left in it

    Delete "$SMPROGRAMS\Multi IDE (Geer).lnk"
    ReadRegStr $0 HKCU "Software\Classes\.geer" ""
    ${If} $0 == "Geer.Program"
        DeleteRegKey HKCU "Software\Classes\.geer"
    ${EndIf}
    DeleteRegKey HKCU "Software\Classes\Geer.Program"
    DeleteRegKey HKCU "${UNINSTALL}"
    DeleteRegKey HKCU "Software\Geer"
    System::Call 'shell32::SHChangeNotify(i 0x08000000, i 0, p 0, p 0)'

    ; Compiled leftovers and settings. Skipped when Geer itself was installed in that place.
    ${If} $INSTDIR != "$LOCALAPPDATA\geer"
        RMDir /r "$LOCALAPPDATA\geer"
    ${EndIf}
    RMDir /r "$APPDATA\geer"
SectionEnd
