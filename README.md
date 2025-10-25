# Shelly Script Manager

A command line tool for managing Scripts and VirtualComponents on Shelly devices.

## Features

- Deploy scripts to multiple Shelly devices from a single config file
- Create and manage VirtualComponents (e.g. switches, timers)
- Template-based script generation with variable substitution based on [Go templating language](https://golangdocs.com/templates-in-golang)
- Automatic script and VirtualComponent discovery and management
- Control script execution state (run/stop)

## Configuration

Create a `config.yaml` file:

```yaml
192.168.1.100:  # Shelly device hostname/IP
  virtualComponents:
    - name: &active "Active"       # Virtual switch for boost control
  scripts:
    - name: "heating-control"      # Script name as configured on device
      template: "heating.js.tmpl"  # Template file path
      run: true                    # Auto-start script after deployment
      values:                      # Template variables
        interval: 60000
        threshold: 21.5
        componentName: *active     # Reference to virtual component

192.168.1.101:  # Another Shelly device
  scripts:
    - name: "lighting"
      template: "lighting.js.tmpl"
      run: false                   # Don't auto-start script
      values:
        onTime: "07:00"
        offTime: "22:00"
```

## Template Example

**Note:** Similar to [Helm](https://helm.sh/), values are in `.Values` context.
Additionally there is a `.VirtualComponents` context that contains a mapping name -> key for all managed VirtualComponents.

```javascript
// templates/heating.js.tmpl
let interval = {{ .Values.interval }};   // Configured via config.yaml
let threshold = {{ .Values.threshold }}; // Configured via config.yaml

let componentKey = '{{ index .VirtualComponents .Values.componentName }}'; // Get virtual component ID

function checkTemp() {
  let temp = Shelly.getComponentStatus("temperature:0");
  if (temp > threshold) {
    Shelly.call("Switch.Set", {"id": 0, "on": false});
  }
}

let timerHandle = null;
let component = Virtual.getHandle(componentKey);
component.on('change', function(event) {
  if (event.value) {
    timerHandle = Timer.set(interval, true, checkTemp);
  } else if timerHandle !== null {
    Timer.clear(timerHandle);
    timerHandle = null;
  }
});

```

## Usage

```bash
shelly-script-manager -config config.yaml
```

## Development

### Requirements

- Go 1.25+
  - Consider using the included DevContainer
- Access to Shelly devices on your network

### Building from Source

```bash
make build
```

## How It Works

1. Reads configuration from YAML file
2. For each configured Shelly device:
   - Creates configured VirtualComponents if they don't exist
   - Discovers available scripts via Shelly RPC API
   - Renders script templates with provided values
   - Deploys scripts to device using `Script.PutCode` RPC method
   - Controls script execution state based on `run` flag

## API Documentation

The tool interacts with the following Shelly RPC endpoints:

- [`GET /rpc/Shelly.GetComponents`](https://shelly-api-docs.shelly.cloud/gen2/ComponentsAndServices/Shelly#shellygetcomponents) - Lists available components including scripts and VirtualComponents
- [`POST /rpc/Script.Create`](https://shelly-api-docs.shelly.cloud/gen2/ComponentsAndServices/Script#scriptcreate) - Creates a new script on the device
- [`POST /rpc/Script.PutCode`](https://shelly-api-docs.shelly.cloud/gen2/ComponentsAndServices/Script#scriptputcode) - Uploads script code to device
- [`POST /rpc/Virtual.Add`](https://shelly-api-docs.shelly.cloud/gen2/DynamicComponents/Virtual/#virtualadd) - Creates a new VirtualComponent on the device
- [`POST /rpc/Virtual.Delete`](https://shelly-api-docs.shelly.cloud/gen2/DynamicComponents/Virtual/#virtualdelete) - Deletes a VirtualComponent on the device
- [`POST /rpc/Script.SetConfig`](https://shelly-api-docs.shelly.cloud/gen2/ComponentsAndServices/Script/#scriptsetconfig) - Set the script config, e.g., "Run on startup"
- [`POST /rpc/Script.Start`](https://shelly-api-docs.shelly.cloud/gen2/ComponentsAndServices/Script#scriptstart) - Starts a script
- [`POST /rpc/Script.Stop`](https://shelly-api-docs.shelly.cloud/gen2/ComponentsAndServices/Script#scriptstop) - Stops a script

For more details see the [Shelly Gen2 API Documentation](https://shelly-api-docs.shelly.cloud/gen2/).

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

MIT License
