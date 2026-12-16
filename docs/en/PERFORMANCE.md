# Performance & health

The **Performance** group in the sidebar plus the **Customize** screen. Everything runs locally and is read-only, except the actions you click (clean memory, quit a program).

| Screen | What it shows / does |
|---|---|
| **Overview** | CPU (load, temperature), memory, disk, battery, network, uptime, suggestions and top consumers |
| **Memory** | Used, cache, free and swap. **Clean memory** and **Forced clean** |
| **Processes** | List by memory/CPU, name filter, **Quit** (with confirmation) |
| **Battery & power** | Charge, health, cycles, temperature, time left |
| **Errors & events** | Recent system errors and crashes |
| **Customize** | Sidebar screens, tray quick-panel cards, alert thresholds |

## Clean memory vs Forced clean

- **Normal:** flushes pending writes and returns the file cache to the system. Fast and safe.
- **Forced:** goes deeper (full cache, fragmented memory, modified pages and swap when there is enough RAM). The computer may feel slower for a few seconds while the cache is rebuilt.
- Neither one **closes programs**. After a forced clean the panel lists the biggest memory holders and you decide what to close.
- **Linux:** needs root (or passwordless `sudo`); otherwise the panel tells you. **macOS:** asks for your administrator password (`purge`). **Windows:** the deep part needs administrator; without it, it trims the working set of programs you can access.
- Cache is not waste: the system gives it back instantly when a program asks. Clean when memory is tight, not as a routine.

## Command line

```
qbshield mem                  # memory usage
qbshield mem clean            # normal clean
qbshield mem clean --forced   # forced clean
qbshield top [--cpu] [-n 15]  # top consumers
qbshield battery              # charge, health, cycles
qbshield events [-n 30]       # recent errors
```

## Customize

Stored in the config (`prefs`). Settings and Customize can never be hidden. Thresholds: disk (% free), memory (% used), battery (%), temperature (°C), days up before suggesting a restart (0 = never) and the tray panel refresh (2–60 s). The tray panel and the assistant use the same thresholds.

## Safeguards

System processes, your own session and QuanticoShield itself cannot be quit. Clean/quit actions only work on the local computer (refused over the remote API).
