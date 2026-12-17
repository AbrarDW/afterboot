# Afterboot

Reopens your apps and windows after you restart, shut down or sign out of Windows 11, and puts them back where they were.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/desktop-dark.png">
  <img src="docs/desktop-light.png" alt="The Desktop screen: a map of two screens showing each saved window in its place, with the rules for the selected app beside it" width="720">
</picture>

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

Choose how long it waits, and how often it saves, in **Settings**:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/settings-dark.png">
  <img src="docs/settings-light.png" alt="The Settings screen: the steps from sign-in to apps reopening, with the snapshot options below" width="720">
</picture>

The **Rules** screen lists every app you have made a choice for:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/rules-dark.png">
  <img src="docs/rules-light.png" alt="The Rules screen: Microsoft Edge is always launched and Notepad is never restored" width="720">
</picture>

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
