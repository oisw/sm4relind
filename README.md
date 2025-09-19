# Sequent Microsystems I2C 4 Relays Card 

Simple pure go "driver" for [Four Relays four HV Inputs 8-Layer Stackable HAT](https://sequentmicrosystems.com/products/four-relays-four-inputs-for-raspberry-pi)

Based on an C library by Sequent Microsystems:
[https://github.com/SequentMicrosystems/4relind-rpi/tree/main] (https://github.com/SequentMicrosystems/4relind-rpi/tree/main)

Warning: code was tested on one card type only

## Testing

The repository contains simple test utility. Utility read and writes relay state to the card with stack value 0:

```
git clone https://github.com/oisw/sm4relind
cd sm4relind
go run ./cmd/test-relay read
go run ./cmd/test-relay write 0x01
```


