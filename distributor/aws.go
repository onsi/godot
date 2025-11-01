package distributor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/onsi/say"
)

type EC2Instance struct {
	ID                 string
	IP                 string
	PreserveOnShutdown bool
}

func SpinUpEC2Instance(ctx context.Context, templateName string, preserveOnShutdown bool) (EC2Instance, error) {
	say.Pln("Spinning up EC2 instance...")
	instance := EC2Instance{}
	id, err := runAws(ctx, "ec2", "run-instances", "--output=text", "--no-cli-pager", "--query", "Instances[*].InstanceId", "--launch-template", "LaunchTemplateName="+templateName)
	if err != nil {
		return EC2Instance{}, err
	}
	instance.ID = id
	instance.PreserveOnShutdown = preserveOnShutdown
	say.Plni(1, "{{green}}Instance ID is %s{{/}}", id)

	for {
		say.Plni(1, "{{gray}}Waiting for running state...{{/}}")
		state, err := runAws(ctx, "ec2", "describe-instances", "--output", "text", "--no-cli-pager", "--query", "Reservations[*].Instances[*].State", "--instance-ids", id)
		if err != nil {
			return EC2Instance{}, err
		}
		if strings.Contains(state, "running") {
			say.Plni(1, "{{green}}Instance is running{{/}}")
			break
		}
		select {
		case <-ctx.Done():
			return EC2Instance{}, fmt.Errorf("cancelled")
		case <-time.After(2 * time.Second):
		}
	}

	for {
		say.Plni(1, "{{gray}}Fetching ip...{{/}}")
		ip, err := runAws(ctx, "ec2", "describe-instances", "--output", "text", "--no-cli-pager", "--query", "Reservations[*].Instances[*].PublicIpAddress", "--instance-ids", id)
		if err != nil {
			return EC2Instance{}, err
		}

		if ip != "" {
			instance.IP = ip
			say.Plni(1, "{{green}}Instance IP is %s{{/}}", ip)
			break
		}
		select {
		case <-ctx.Done():
			return EC2Instance{}, fmt.Errorf("cancelled")
		case <-time.After(1 * time.Second):
		}
	}

	for {
		say.Plni(1, "{{gray}}Attempting SSH connection...{{/}}")
		cmd := exec.CommandContext(ctx, "ssh", "-oStrictHostKeyChecking=accept-new", "ec2-user@"+instance.IP, "echo hello-godot")
		output, err := cmd.Output()
		if err == nil && strings.Contains(string(output), "hello-godot") {
			say.Plni(1, "{{green}}SSH connection established{{/}}")
			break
		}
		select {
		case <-ctx.Done():
			return EC2Instance{}, fmt.Errorf("cancelled")
		case <-time.After(1 * time.Second):
		}
	}

	return instance, nil
}

func TerminateInstances(ctx context.Context, instances []EC2Instance) error {
	if len(instances) == 0 {
		return nil
	}
	say.Pln("Terminating EC2 instances...")
	ids := make([]string, len(instances))
	for i, instance := range instances {
		if instance.PreserveOnShutdown {
			say.Plni(1, "{{gray}}Preserving instance %s at %s{{/}}", instance.ID, instance.IP)
			continue
		}
		ids[i] = instance.ID
	}
	if len(ids) == 0 {
		return nil
	}
	_, err := runAws(ctx, append([]string{"ec2", "terminate-instances", "--no-cli-pager", "--instance-ids"}, ids...)...)
	return err
}

func runAws(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "aws", args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
