// Package service shares credential loading and preview checks between integrations.
package service

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
	"os"
)

func Config(prefix string) (map[string]string, error) {
	env, err := godotenv.Read(".env")
	if err != nil && !os.IsNotExist(err) {
		return nil, errors.New("cannot parse .env")
	}
	cfg := map[string]string{}
	for _, field := range []string{"EMAIL", "PASSWORD", "BOX"} {
		key := prefix + "_" + field
		cfg[field] = env[key]
		if val, ok := os.LookupEnv(key); ok {
			cfg[field] = val
		}
	}
	if cfg["EMAIL"] == "" || cfg["PASSWORD"] == "" {
		return nil, fmt.Errorf("set %s_EMAIL and %s_PASSWORD", prefix, prefix)
	}
	return cfg, nil
}

func Add(group *cobra.Command, use, description string, args cobra.PositionalArgs, write bool, run func(*cobra.Command, []string) error) *cobra.Command {
	c := &cobra.Command{Use: use, Short: description, Args: args, RunE: run, Annotations: map[string]string{"effect": "read"}}
	if write {
		c.Annotations["effect"] = "remote-write-with-confirmation"
		c.Flags().String("confirm", "", "Apply this exact preview token")
	}
	group.AddCommand(c)
	return c
}

// Change binds approval to the current account, action and observed state.
func Change(account, action, confirm string, state any, apply func() (any, error)) (any, error) {
	data, err := json.Marshal([]any{account, action, state})
	if err != nil {
		return nil, err
	}
	token := fmt.Sprintf("%x", sha256.Sum256(data))[:24]
	if confirm == "" {
		return map[string]any{"action": action, "preview": state, "token": token}, nil
	}
	if confirm != token {
		return nil, errors.New("preview changed or invalid token. Review again")
	}
	result, err := apply()
	if err != nil {
		return nil, fmt.Errorf("%w. Verify remote state before retrying", err)
	}
	return result, nil
}
