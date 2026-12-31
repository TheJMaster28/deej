@ECHO OFF

REM set repo root in relation to script path to avoid cwd dependency
SET "DEEJ_ROOT=%~dp0..\..\..\.."
SET "RSRC=go run github.com/akavel/rsrc@v0.10.2"
SET "ASSETS=%DEEJ_ROOT%\pkg\deej\assets"

REM the go linker needs a resource file matching the target architecture, and picks it by the file name's suffix
FOR %%A IN (amd64 386) DO (
    ECHO Creating pkg/deej/cmd/rsrc_windows_%%A.syso
    %RSRC% -arch %%A -manifest "%ASSETS%\deej.manifest" -ico "%ASSETS%\logo.ico" -o "%DEEJ_ROOT%\pkg\deej\cmd\rsrc_windows_%%A.syso"
    IF ERRORLEVEL 1 GOTO RSRCFAIL
)

ECHO Done.
GOTO DONE

:RSRCFAIL
ECHO Failed to create resource files. See above output for details.
EXIT /B 1

:DONE
