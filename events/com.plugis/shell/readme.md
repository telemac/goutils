# com.plugis.shell cloud events

Topic : com.plugis.shell.B8:27:EB:E7:B3:4E

Cloud events :
- Type : com.plugis.shell.command
- parameters : {"command": ["df","-lh","/"]}
- The service stops the command after five minutes by default. Set the optional
  CloudEvent `timeout` attribute (outside `data`) to a positive number of whole
  seconds to request a shorter limit. Values above 300 are capped at 300.
  The `event-sender -timeout` flag only controls how long the sender waits for a reply.
- sample : 
nats pub -s 'https://nats1.plugis.com' 'com.plugis.shell.B8:27:EB:E7:B3:4E' '{"type": "com.plugis.shell.command","data": {"command": ["df","-lh","/"]}, "id": "123","source": "manual","specversion": "1.0"}'

event-sender -type 'com.plugis.shell.command' -data '{"command": ["hostname"]}' -topic "com.plugis.shell.B8:27:EB:E7:B3:4E" -request

event-sender -type 'com.plugis.shell.command' -data '{"command": ["hostname"]}' -topic "com.plugis.shell.B8:27:EB:E7:B3:4E" -request

## restart remote-access service
event-sender -server "nats://nats1.plugis.com:443" -type 'com.plugis.shell.command' -data '{"command": ["sh","-c","sudo service remote-access restart"]}' -topic "com.plugis.shell.2C:94:64:02:4C:A3" -timeout 5 -request

