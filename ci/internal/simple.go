package internal

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"regexp"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

func ptrTo[T any](v T) *T { return &v }

var (
	successRegexp        = regexp.MustCompile(`^.+Public IP address is .+$`)
	portForwardingRegexp = regexp.MustCompile(`port forwarded is \d`)
)

func runContainerTest(ctx context.Context, env []string,
	regexps []*regexp.Regexp, timeout time.Duration, logger Logger,
) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	dockerClient, err := client.New(client.FromEnv)
	if err != nil {
		return fmt.Errorf("creating Docker client: %w", err)
	}
	defer dockerClient.Close()

	config := &container.Config{
		Image:       "pr0tun",
		StopTimeout: ptrTo(3),
		Env:         env,
	}
	hostConfig := &container.HostConfig{
		AutoRemove: true,
		CapAdd:     []string{"NET_ADMIN", "NET_RAW"},
	}
	response, err := dockerClient.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config:     config,
		HostConfig: hostConfig,
	})
	if err != nil {
		return fmt.Errorf("creating container: %w", err)
	}
	for _, warning := range response.Warnings {
		fmt.Println("Warning during container creation:", warning)
	}
	containerID := response.ID
	defer stopContainer(dockerClient, containerID)

	beforeStartTime := time.Now()

	_, err = dockerClient.ContainerStart(ctx, containerID, client.ContainerStartOptions{})
	if err != nil {
		return fmt.Errorf("starting container: %w", err)
	}

	return waitForLogLines(ctx, dockerClient, containerID, beforeStartTime, regexps, logger)
}

func stopContainer(dockerClient *client.Client, containerID string) {
	const stopTimeout = 5 * time.Second // must be higher than 3s, see above [container.Config]'s StopTimeout field
	stopCtx, stopCancel := context.WithTimeout(context.Background(), stopTimeout)
	defer stopCancel()

	_, err := dockerClient.ContainerStop(stopCtx, containerID, client.ContainerStopOptions{})
	if err != nil {
		fmt.Println("failed to stop container:", err)
	}
}

func waitForLogLines(ctx context.Context, dockerClient *client.Client, containerID string,
	beforeStartTime time.Time, regexps []*regexp.Regexp, logger Logger,
) error {
	logOptions := client.ContainerLogsOptions{
		ShowStdout: true,
		Follow:     true,
		Since:      beforeStartTime.Format(time.RFC3339Nano),
	}

	reader, err := dockerClient.ContainerLogs(ctx, containerID, logOptions)
	if err != nil {
		return fmt.Errorf("error getting container logs: %w", err)
	}
	defer reader.Close()

	regexpMatched := 0

	var linesSeen []string
	scanner := bufio.NewScanner(reader)
	for ctx.Err() == nil {
		if scanner.Scan() {
			line := scanner.Text()
			if len(line) > 8 { // remove Docker log prefix
				line = line[8:]
			}
			linesSeen = append(linesSeen, line)
			regex := regexps[regexpMatched]
			if regex.MatchString(line) {
				fmt.Println("✅ Expected line logged:", line)
				if regexpMatched == len(regexps)-1 {
					return nil
				}
				regexpMatched++
			}
			continue
		}
		err := scanner.Err()
		if err != nil && err != io.EOF {
			logSeenLines(linesSeen)
			return fmt.Errorf("reading log stream: %w", err)
		}

		// The scanner is either done or cannot read because of EOF
		logger.Info("the log scanner stopped")
		logSeenLines(linesSeen)

		// Check if the container is still running
		inspect, err := dockerClient.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
		if err != nil {
			return fmt.Errorf("inspecting container: %w", err)
		}
		if !inspect.Container.State.Running {
			return fmt.Errorf("container stopped unexpectedly while waiting for log line. Exit code: %d",
				inspect.Container.State.ExitCode)
		}
	}

	return ctx.Err()
}

func logSeenLines(lines []string) {
	fmt.Println("Logs seen so far:")
	for _, line := range lines {
		fmt.Println("  " + line)
	}
}
