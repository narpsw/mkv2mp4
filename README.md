# 🎬 mkv2mp4

A fast, cross-platform command-line utility written in **Go (Golang)**
to convert MKV video files to MP4 using **FFmpeg**.

This tool is optimized for **speed** and **quality preservation** by
using stream copying (`-c copy`), which **remuxes** the video/audio
streams into a new MP4 container **without re-encoding**.

I wanted to publish this tool because I think it aligns perfectly with the Unix philosophy because a simple Go program acts as a specialized, single-purpose wrapper that does one thing well: it efficiently manages the inputs and calls a larger, complex tool (ffmpeg) to perform the heavy lifting.

------------------------------------------------------------------------

## ✨ Key Features

-   🚀 **Extremely Fast:** Conversions take seconds, not minutes.
-   💻 **Cross-Platform:** Single-file executable for Windows, macOS,
    and Linux.
-   ✅ **Reliable Path Handling:** Works correctly with file paths
    containing spaces.

------------------------------------------------------------------------

## 🛠️ Prerequisites

You must have **FFmpeg** installed and available in your system PATH.

### FFmpeg Installation

-   **Windows (winget):**

    ``` bash
    winget install ffmpeg
    ```

-   **Mac (Homebrew):**

    ``` bash
    brew install ffmpeg
    ```

-   **Linux (APT):**

    ``` bash
    sudo apt install ffmpeg
    ```

### Optional: Go (Golang)

Required only if you plan to build the executable yourself.

------------------------------------------------------------------------

## Usage

### 1. Simple Conversion

``` bash
./mkv2mp4 "path/to/my video file.mkv"
```

The resulting **.mp4** file will be created in the same directory as the
input file.

------------------------------------------------------------------------

### 2. (Recommended) Add to PATH

Instructions for Windows, macOS, and Linux.

For the best experience, you should add the directory containing the compiled mkv2mp4 binary to your system's PATH environment variable. This allows you to run the program from any directory.
Windows (PowerShell/Command Prompt)

-   Move the mkv2mp4.exe file to a permanent, easily accessible directory (e.g., C:\Tools\).

-   Open the Start menu and search for "Edit the system environment variables".

-    Click "Environment Variables...".

-    Under "System variables", find the Path variable and click Edit.

-    Click "New" and add the full path to your directory (e.g., C:\Tools).

-    Click OK on all windows. You may need to restart your terminal for the change to take effect.

macOS / Linux (Bash/Zsh)

-    Move the mkv2mp4 executable to a common user binary directory, such as /usr/local/bin. You may need sudo.

``` bash
# Assuming the binary is in your current directory
sudo mv mkv2mp4 /usr/local/bin/

# Verify it's executable
sudo chmod +x /usr/local/bin/mkv2mp4

#Once added to the PATH, you can run the program directly
mkv2mp4 "my vide file.mkv"
```

------------------------------------------------------------------------

## 🏗️ Building from Source

``` bash
git clone https://github.com/narpsw/mkv2mp4.git
cd mkv2mp4
go build -o mkv2mp4 main.go
```

------------------------------------------------------------------------

## Contributing

Contributions are welcome!

------------------------------------------------------------------------

## License

MIT License


