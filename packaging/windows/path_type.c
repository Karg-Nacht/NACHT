// SPDX-License-Identifier: GPL-3.0-only
#include <windows.h>
#include <ktmw32.h>
#include <msiquery.h>

static const WCHAR environment_key[] =
    L"SYSTEM\\CurrentControlSet\\Control\\Session Manager\\Environment";

// Only the existing string type crosses the Windows Installer privilege boundary.
// The standard Environment table owns the individual directory entry.
__declspec(dllexport) UINT WINAPI CapturePathType(MSIHANDLE install) {
    HKEY key;
    DWORD type = REG_NONE;
    LSTATUS rc = RegOpenKeyExW(HKEY_LOCAL_MACHINE, environment_key, 0, KEY_QUERY_VALUE, &key);
    if (rc != ERROR_SUCCESS) return ERROR_INSTALL_FAILURE;
    rc = RegQueryValueExW(key, L"Path", NULL, &type, NULL, NULL);
    RegCloseKey(key);
    if (rc != ERROR_SUCCESS && rc != ERROR_FILE_NOT_FOUND) return ERROR_INSTALL_FAILURE;
    if (rc == ERROR_SUCCESS && type != REG_SZ && type != REG_EXPAND_SZ) return ERROR_INSTALL_FAILURE;
    const WCHAR *kind = rc == ERROR_FILE_NOT_FOUND ? L"0" : type == REG_SZ ? L"1" : L"2";
    if (MsiSetPropertyW(install, L"RestorePathType", kind) != ERROR_SUCCESS ||
        MsiSetPropertyW(install, L"RollbackPathType", kind) != ERROR_SUCCESS) return ERROR_INSTALL_FAILURE;
    return ERROR_SUCCESS;
}

__declspec(dllexport) UINT WINAPI RestorePathType(MSIHANDLE install) {
    WCHAR kind[2];
    DWORD chars = ARRAYSIZE(kind);
    if (MsiGetPropertyW(install, L"CustomActionData", kind, &chars) != ERROR_SUCCESS || chars != 1)
        return ERROR_INSTALL_FAILURE;
    if (kind[0] == L'0') return ERROR_SUCCESS;
    if (kind[0] != L'1' && kind[0] != L'2') return ERROR_INSTALL_FAILURE;
    DWORD desired = kind[0] == L'1' ? REG_SZ : REG_EXPAND_SZ;

    // Keep edits made by other software. Never reconstruct PATH from the
    // install-time value. A concurrent registry write must conflict, not be lost.
    HANDLE tx = CreateTransaction(NULL, NULL, 0, 0, 0, 0, NULL);
    if (tx == INVALID_HANDLE_VALUE) return ERROR_INSTALL_FAILURE;
    HKEY key = NULL;
    BYTE *data = NULL;
    DWORD type = REG_NONE, bytes = 0;
    LSTATUS rc = RegOpenKeyTransactedW(HKEY_LOCAL_MACHINE, environment_key, 0,
        KEY_QUERY_VALUE | KEY_SET_VALUE, &key, tx, NULL);
    if (rc == ERROR_SUCCESS) rc = RegQueryValueExW(key, L"Path", NULL, &type, NULL, &bytes);
    if (rc == ERROR_SUCCESS && type != desired) {
        if ((type != REG_SZ && type != REG_EXPAND_SZ) || bytes > 1024 * 1024)
            rc = ERROR_INVALID_DATA;
        if (rc == ERROR_SUCCESS) {
            data = HeapAlloc(GetProcessHeap(), 0, bytes);
            if (!data) rc = ERROR_OUTOFMEMORY;
        }
        if (rc == ERROR_SUCCESS) rc = RegQueryValueExW(key, L"Path", NULL, &type, data, &bytes);
        if (rc == ERROR_SUCCESS) rc = RegSetValueExW(key, L"Path", 0, desired, data, bytes);
    }
    if (data) HeapFree(GetProcessHeap(), 0, data);
    if (key) RegCloseKey(key);
    if (rc == ERROR_SUCCESS && !CommitTransaction(tx)) rc = GetLastError();
    CloseHandle(tx);
    return rc == ERROR_SUCCESS || rc == ERROR_FILE_NOT_FOUND ? ERROR_SUCCESS : ERROR_INSTALL_FAILURE;
}
