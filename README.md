# Afterboot

Reopens your apps and windows after you restart, shut down or sign out of Windows 11, and puts them back where they were.

## Install

Run `afterboot-setup-<version>.exe`. It installs for your account only and doesn't need administrator rights.

Afterboot isn't code-signed, so Windows may say **Windows protected your PC**. Choose **More info**, then **Run anyway**. If Smart App Control is on, Windows may block it with no way around.

**Portable version:** unzip `afterboot-portable-<version>.zip` and run `afterboot.exe`. Keep both `.exe` files in the same folder. If you move the folder, turn **Start at sign-in** on again in Settings.

## Use

Afterboot lives near the clock, possibly behind the **^** arrow. Click its icon for the menu.

- **Restore now** reopens your previous session, or the last snapshot you saved yourself.
- **Save snapshot now** remembers what is open right now.
- **View last snapshot** opens a map of your screens with each saved window in its place. Select a window to choose what happens to that app, such as **Never restore**.
- **Settings** has the timing options.
- **Pause** stops automatic saving and restoring until you turn it off.

After you sign in, Afterboot waits a moment, shows a short countdown, then reopens your apps.

## Limits

- It reopens apps, not unsaved work.
- Browser tabs come back only if the browser is set to continue where you left off.
- Apps that ran as administrator are listed in the restore report, where you can open them with a click.
- File Explorer tabs come back as separate windows.
- Everything opens on the current virtual desktop.

## Your data

Everything stays on your PC in `%LOCALAPPDATA%\Afterboot`. Snapshots contain program paths, launch arguments and folder paths as readable text. Window titles aren't stored.

## Credits

The window uses the Hanken Grotesk font, under the [SIL Open Font License](frontend/public/font-license.txt).

## Build

You need Go, Node.js and, for the installer, Inno Setup 6.

- `build.ps1` tests and builds the programs into `bin`.
- `package.ps1` also makes the installer and portable zip in `dist`. Set the version in `version.txt`.
