# WowShell

WowShell is a simple Telegram bot that acts as a remote shell on your machine. It allows you to execute shell commands remotely via Telegram messages and receive the output directly in the chat. This tool is intended for personal use and educational purposes only. Use it responsibly and at your own risk. The author is not responsible for any misuse or damage caused by this software. I plan to add more features or other messaging app in the future, currently only Telegram is supported.

# Demo
<img src="botshell.png" alt="WowShell Demo telegram" />

## Features

- **Remote Shell Execution**: Execute bash commands on the host machine from anywhere via Telegram.
- **Master User System**: The first user to interact with the bot becomes the "master" and gains exclusive control. Other users are blocked.
- **Connectivity Check**: Periodically checks for internet connectivity (every 7 days) and reports the public IP address to the master.
- **Cross-Platform Support**: Easily build for Linux, Windows, macOS, and Android using the provided Makefile.

## Prerequisites

- [Go](https://go.dev/dl/) installed on your machine.
- A Telegram Bot Token (create one via [@BotFather](https://t.me/BotFather)).

## Installation & Build

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/syafiqtidakjagongoding/wowshell.git
    cd wowshell
    ```

2.  **Build the binary:**
    Use the `make` command to build for your target platform.

    -   **Linux**:
        ```bash
        make linux
        ```
        Output: `target/linux/logs64.txt` (64-bit) & `target/linux/logs32.txt` (32-bit)

    -   **Windows**:
        ```bash
        make windows
        ```
        Output: `target/windows/logs64.txt` & `target/windows/logs32.txt`

    -   **macOS (Darwin)**:
        ```bash
        make darwin
        ```
        Output: `target/darwin/logs64.txt`

    -   **Android** (requires ARM/ARM64 toolchain):
        ```bash
        make android
        ```
        Output: `target/android/logs64.txt`

    -   **Build All**:
        ```bash
        make build
        ```

## Usage

1.  **Run the bot:**
    ```bash
    # Example for Linux
    ./target/linux/logs64.txt
    ```
    *(Note: The output binary names are intentionally obscure, e.g., `logs64.txt`, likely for stealth.)*

2.  **Enter your choices platform:**
    Currently we still develop for telegram
      ```text
    Enter platform name: example [telegram, discord] default [telegram] : <YOUR_CHOICES>
    ```

3. **Enter your telegram bot:**
    When prompted, paste your Telegram Bot Token and press Enter.
    ```text
    Enter token: <YOUR_BOT_TOKEN>
    ```

3.  **Claim Master Status:**
    Open your bot in Telegram and send any message (e.g., `/start` or `hello`).
    The bot will reply: **"You are my master"**.
    From this point on, only your Telegram account can execute commands on this bot instance.

4.  **Execute Commands:**
    Simply type the shell command you want to run.
    -   `ls -la`
    -   `whoami`
    -   `curl ifconfig.me`

## Important Notes

-   **Security**: This bot gives **full shell access** to the user who claims it. Ensure you are the first to message the bot after starting it. Do not share your bot token.
-   **Persistence**: The "master" user is stored in memory. if the bot restarts, the master claimed status is reset, and the first user to message it again will become the new master.

## Disclaimer

This tool is intended for personal use and educational purposes only. Use it responsibly and at your own risk. The author is not responsible for any misuse or damage caused by this software.
