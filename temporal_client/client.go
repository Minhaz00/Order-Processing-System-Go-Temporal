package temporal_client

import (
    "log"

    "go.temporal.io/sdk/client"
)

func NewTemporalClient(hostPort string) (client.Client, error) {
    // Create the client object just once per process
    c, err := client.Dial(client.Options{
        HostPort: hostPort,
    })
    if err != nil {
        return nil, err
    }

    log.Printf("Connected to Temporal server at %s", hostPort)
    return c, nil
}