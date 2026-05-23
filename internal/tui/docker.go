package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/noosxe/llama-launcher/internal/config"
)

func expandPath(pathStr string) string {
	if pathStr == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			return home
		}
	} else if strings.HasPrefix(pathStr, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, pathStr[2:])
		}
	}
	return pathStr
}

func BuildDockerCmd(cfg *config.Config, m *config.Model) (*exec.Cmd, error) {
	containerImage := m.ContainerImage
	if containerImage == "" {
		containerImage = cfg.ContainerImage
	}
	if containerImage == "" {
		return nil, fmt.Errorf("container_image not configured")
	}

	modelDir := m.ModelDir
	if modelDir == "" {
		modelDir = cfg.ModelDir
	}
	if modelDir == "" && m.ModelPath != "" {
		modelDir = filepath.Dir(m.ModelPath)
	}
	if modelDir == "" {
		return nil, fmt.Errorf("model directory not configured")
	}
	
	modelDir = expandPath(modelDir)
	if absDir, err := filepath.Abs(modelDir); err == nil {
		modelDir = absDir
	}

	modelFile := m.ModelFile
	if modelFile == "" {
		modelFile = m.ModelPath
		if modelFile != "" {
			modelFile = filepath.Base(m.ModelPath)
		}
	}

	hostPort := m.HostPort
	if hostPort == 0 {
		hostPort = cfg.Port
	}
	if hostPort == 0 {
		hostPort = 8080 // default
	}

	containerPort := m.ContainerPort
	if containerPort == 0 {
		containerPort = 8080
	}

	dockerArgs := []string{
		"run", "-d",
		"--name", m.ContainerName,
		"--gpus", "all",
		"-p", fmt.Sprintf("%d:%d", hostPort, containerPort),
		"-v", fmt.Sprintf("%s:/models:ro", modelDir),
		"--rm",
		containerImage,
		"-m", fmt.Sprintf("/models/%s", modelFile),
		"--port", fmt.Sprintf("%d", containerPort),
		"--host", "0.0.0.0",
	}

	if m.GPULayers > 0 {
		dockerArgs = append(dockerArgs, "--n-gpu-layers", fmt.Sprintf("%d", m.GPULayers))
	}
	if m.ContextSize > 0 {
		dockerArgs = append(dockerArgs, "-c", fmt.Sprintf("%d", m.ContextSize))
	}
	if m.Threads > 0 {
		dockerArgs = append(dockerArgs, "-t", fmt.Sprintf("%d", m.Threads))
	}
	if m.BatchSize > 0 {
		dockerArgs = append(dockerArgs, "-b", fmt.Sprintf("%d", m.BatchSize))
	}

	nPredict := m.NPredict
	if nPredict == 0 {
		nPredict = cfg.NPredict
	}
	if nPredict != 0 {
		dockerArgs = append(dockerArgs, "-n", fmt.Sprintf("%d", nPredict))
	}

	chatTemplate := m.ChatTemplate
	if chatTemplate == "" {
		chatTemplate = cfg.ChatTemplate
	}
	if chatTemplate != "" {
		dockerArgs = append(dockerArgs, "--chat-template", chatTemplate)
	}

	kvCacheQuantKey := m.KVCacheQuantKey
	if kvCacheQuantKey == "" {
		kvCacheQuantKey = cfg.KVCacheQuantKey
	}
	if kvCacheQuantKey != "" {
		dockerArgs = append(dockerArgs, "-ctk", kvCacheQuantKey)
	}

	kvCacheQuantVal := m.KVCacheQuantVal
	if kvCacheQuantVal == "" {
		kvCacheQuantVal = cfg.KVCacheQuantVal
	}
	if kvCacheQuantVal != "" {
		dockerArgs = append(dockerArgs, "-ctv", kvCacheQuantVal)
	}

	jinja := true
	if m.Jinja != nil {
		jinja = *m.Jinja
	} else if cfg.Jinja != nil {
		jinja = *cfg.Jinja
	}
	if jinja {
		dockerArgs = append(dockerArgs, "--jinja")
	}

	var temp *float64
	if m.Temp != nil {
		temp = m.Temp
	} else if cfg.Temp != nil {
		temp = cfg.Temp
	}
	if temp != nil {
		dockerArgs = append(dockerArgs, "--temp", fmt.Sprintf("%g", *temp))
	}

	var topP *float64
	if m.TopP != nil {
		topP = m.TopP
	} else if cfg.TopP != nil {
		topP = cfg.TopP
	}
	if topP != nil {
		dockerArgs = append(dockerArgs, "--top-p", fmt.Sprintf("%g", *topP))
	}

	var topK *int
	if m.TopK != nil {
		topK = m.TopK
	} else if cfg.TopK != nil {
		topK = cfg.TopK
	}
	if topK != nil {
		dockerArgs = append(dockerArgs, "--top-k", fmt.Sprintf("%d", *topK))
	}

	var presencePenalty *float64
	if m.PresencePenalty != nil {
		presencePenalty = m.PresencePenalty
	} else if cfg.PresencePenalty != nil {
		presencePenalty = cfg.PresencePenalty
	}
	if presencePenalty != nil {
		dockerArgs = append(dockerArgs, "--presence-penalty", fmt.Sprintf("%g", *presencePenalty))
	}

	var minP *float64
	if m.MinP != nil {
		minP = m.MinP
	} else if cfg.MinP != nil {
		minP = cfg.MinP
	}
	if minP != nil {
		dockerArgs = append(dockerArgs, "--min-p", fmt.Sprintf("%g", *minP))
	}

	specType := m.SpecType
	if specType == "" {
		specType = cfg.SpecType
	}
	if specType != "" {
		dockerArgs = append(dockerArgs, "--spec-type", specType)
	}

	var specDraftNMax *int
	if m.SpecDraftNMax != nil {
		specDraftNMax = m.SpecDraftNMax
	} else if cfg.SpecDraftNMax != nil {
		specDraftNMax = cfg.SpecDraftNMax
	}
	if specDraftNMax != nil {
		dockerArgs = append(dockerArgs, "--spec-draft-n-max", fmt.Sprintf("%d", *specDraftNMax))
	}

	return exec.Command("docker", dockerArgs...), nil
}

func BuildDockerLogsCmd(containerName string) *exec.Cmd {
	return exec.Command("docker", "logs", "-f", containerName)
}
