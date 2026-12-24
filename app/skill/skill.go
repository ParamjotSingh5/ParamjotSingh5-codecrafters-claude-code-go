package skill

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/codecrafters-io/claude-code-starter-go/app/tools"
)

type Manager struct {
	skills map[string]Skill
}

type Skill interface {
	Name() string
	Description() string
	Body() string
}

type agentSkill struct {
	name        string
	description string
	body        string
}

func (s *agentSkill) Name() string        { return s.name }
func (s *agentSkill) Description() string { return s.description }
func (s *agentSkill) Body() string        { return s.body }

// ParseSkill parses a SKILL.md string (YAML frontmatter + Markdown body) into a Skill.
func ParseSkill(raw string) (Skill, error) {
	// Normalize Windows line endings
	raw = strings.ReplaceAll(raw, "\r\n", "\n")

	if !strings.HasPrefix(raw, "---\n") {
		return nil, fmt.Errorf("missing opening YAML frontmatter delimiter '---'")
	}

	// Find the closing '---' delimiter after the first line
	rest := raw[4:]
	before, after, ok0 := strings.Cut(rest, "\n---\n")
	var yamlBlock, body string

	if ok0 {
		yamlBlock = before
		body = strings.TrimSpace(after)
	} else if strings.HasSuffix(rest, "\n---") {
		// Edge case: file ends immediately after closing '---' with nobody
		yamlBlock = rest[:len(rest)-4]
		body = ""
	} else {
		return nil, fmt.Errorf("missing closing YAML frontmatter delimiter '---'")
	}

	yamlParser := &tools.YAMLParser{}

	// Use the YAML parser we built earlier
	parsed, err := yamlParser.ParseYaml(yamlBlock)
	if err != nil {
		return nil, fmt.Errorf("failed to parse frontmatter YAML: %w", err)
	}

	meta, ok := parsed.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("expected YAML frontmatter to be a key-value map")
	}

	// Extract and validate required fields
	name, _ := meta["name"].(string)
	if name == "" {
		return nil, fmt.Errorf("missing or invalid required field: 'name'")
	}

	description, _ := meta["description"].(string)
	if description == "" {
		return nil, fmt.Errorf("missing or invalid required field: 'description'")
	}

	return &agentSkill{
		name:        name,
		description: description,
		body:        body,
	}, nil
}

func NewManager() *Manager {
	m := &Manager{
		skills: make(map[string]Skill),
	}

	return m
}

func (m *Manager) ToAdvertiseSkills() string {
	accessibleSkills := "You have access to the following skills:\n\n"

	var skillFrontMatter strings.Builder

	for _, skill := range m.skills {

		fmt.Println("appending skill frontmatter: " + "- " + skill.Name() + ": " + skill.Description())

		skillFrontMatter.WriteString("- " + skill.Name() + ": " + skill.Description())
	}

	return accessibleSkills + skillFrontMatter.String()
}

func (m *Manager) LoadSkills() {
	entries, err := os.ReadDir(".claude/skills")

	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range entries {

		fileName := ".claude/skills/" + entry.Name() + "/SKILL.md"

		fileContent, err := os.ReadFile(fileName)

		if err != nil {
			log.Fatal(err)
		}

		skill, err := ParseSkill(string(fileContent))

		if err != nil {
			log.Panic("Error reading skill file content: " + skill.Name())
			return
		}

		m.skills[skill.Name()] = skill

		log.Printf("Added skill: %s, skill desc: %s, skill body: %s", skill.Name(), skill.Description(), skill.Body())
	}

	log.Printf("Total skills loaded: %d", len(m.skills))
}

func (m *Manager) Register(skill Skill) {
	m.skills[skill.Name()] = skill
}

func (m *Manager) Get(name string) (Skill, bool) {
	skill, ok := m.skills[name]
	return skill, ok
}

func (m *Manager) List() []Skill {

	result := make([]Skill, 0, len(m.skills))

	for i, tool := range m.skills {
		log.Print(i)
		result = append(result, tool)
	}

	return result
}
