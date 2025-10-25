# Shelly Script Manager

A command line tool for managing scripts on Shelly devices.

## Features

- Deploy scripts to multiple Shelly devices from a single config file
- Template-based script generation with variable substitution based on [Go templating language](https://golangdocs.com/templates-in-golang)
- Automatic script discovery and management

## Configuration

Create a `config.yaml` file:

```yaml
192.168.1.100:  # Shelly device hostname/IP
  scripts:
    - name: "heating-control"      # Script name as configured on device
      template: "heating.js.tmpl"  # Template file path
      values:                      # Template variables
        interval: 60000
        threshold: 21.5

192.168.1.101:  # Another Shelly device
  scripts:
    - name: "lighting"
      template: "lighting.js.tmpl"
      values:
        onTime: "07:00"
        offTime: "22:00"
```

## Template Example

**Note:** Similar to [Helm](https://helm.sh/), all values are in the `.Values` context.

```javascript
// templates/heating.js.tmpl
let interval = {{ .Values.interval }};   // Configured via config.yaml
let threshold = {{ .Values.threshold }}; // Configured via config.yaml

function checkTemp() {
  let temp = Shelly.getComponentStatus("temperature:0");
  if (temp > threshold) {
    Shelly.call("Switch.Set", {"id": 0, "on": false});
  }
}

Timer.set(interval, true, checkTemp);
```

## Usage

```bash
shelly-script-manager -config config.yaml
```

## Development

### Requirements
- Go 1.25+
- Access to Shelly devices on your network

### Building from Source

```bash
make build
```

## How It Works

1. Reads configuration from YAML file
2. For each configured Shelly device:
   - Discovers available scripts via Shelly RPC API
   - Renders script templates with provided values
   - Deploys scripts to device using `script.putcode` RPC method

## API Documentation

The tool interacts with the following Shelly RPC endpoints:

- `GET /rpc/Shelly.GetComponents` - Lists available components including scripts
- `POST /rpc/Script.Create` - Creates a new script on the device
- `POST /rpc/Script.PutCode` - Uploads script code to device

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License
