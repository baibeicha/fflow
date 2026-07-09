# 🌍 Localization (i18n)

`fflow` is built with a robust i18n subsystem. It natively supports **English (`en`)** and **Russian (`ru`)**.

The language setting affects:
- CLI command help (`--help`)
- Interactive spinners and progress bars
- Success and Error messages
- Pre-configured PDF presets (e.g., auto-translating "Table" to "Таблица").

### Changing the Language

You can persistently change the UI language using the `locale` command.

```bash
# Set language to Russian
fflow locale ru

# Set language to English
fflow locale en
```

*Note: The configuration is saved locally in your user's OS config directory.*
