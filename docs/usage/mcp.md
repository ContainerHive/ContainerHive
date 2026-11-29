# Integration with AI agents

ContainerHive provides an MCP (Model Context Protocol) integration that enables AI assistants to manage container images
programmatically.

## Usage

Start the MCP server:

```bash
ch mcp --project /path/to/project
```

The server uses stdio transport, making it compatible with MCP clients like Claude Code, Cursor, and other AI
assistants.

## AI usage

ContainerHive's MCP server enables AI assistants to interact with your container project. When configured, AI can:

- **List and inspect images** — Query all configured images, their variants, tags, and versions
- **Get dependencies** — Understand build order by retrieving forward/reverse dependencies
- **Add new images** — Create new image directories with starter Dockerfiles and configuration
- **Add variants** — Extend existing images with new variants (for example, `-slim`, `-alpine`)
- **Query schemas** — Retrieve JSON schemas for validation and autocomplete
- **Search documentation** — Find relevant docs within your project context

### Typical workflow

1. **Configure the MCP server** in your AI client's settings (see MCP client configuration below)
2. **Ask the AI to inspect your project** — for example, "Which images does this project define?"
3. **Request builds or modifications** — for example, "Build the `api` image for linux/amd64"
4. **Iterate on changes** — The AI can add new images or variants based on your requirements

The MCP server acts as a bridge between the AI's natural language and your container infrastructure.

## MCP client configuration

=== "OpenCode"

    **CLI:**
    ```bash
    opencode mcp add containerhive -- ch mcp --project ${workspace}
    ```

    **Or JSON** in `~/.opencode/mcp.json`:
    ```json title="~/.opencode/mcp.json"
    {
      "mcpServers": {
        "containerhive": {
          "command": "ch",
          "args": [
            "mcp",
            "--project",
            "${workspace}"
          ]
        }
      }
    }
    ```

=== "Claude Code"

    **CLI:**
    ```bash
    claude mcp add containerhive -- ch mcp --project ${workspace}
    ```

    **Or JSON** at user scope in `~/.claude.json`:
    ```json title="~/.claude.json"
    {
      "mcpServers": {
        "containerhive": {
          "command": "ch",
          "args": [
            "mcp",
            "--project",
            "${workspace}"
          ]
        }
      }
    }
    ```

    **Or project-scoped** in project root:
    ```json title=".mcp.json"
    {
      "mcpServers": {
        "containerhive": {
          "command": "ch",
          "args": [
            "mcp",
            "--project",
            "${workspace}"
          ]
        }
      }
    }
    ```

=== "Claude Desktop"

    Add to `~/Library/Application Support/Claude/settings.json`:

    ```json title="~/Library/Application Support/Claude/settings.json"
    {
      "mcpServers": {
        "containerhive": {
          "command": "ch",
          "args": [
            "mcp",
            "--project",
            "/path/to/project"
          ]
        }
      }
    }
    ```

=== "Cursor"

    Add to `~/.cursor/mcp.json`:

    ```json title="~/.cursor/mcp.json"
    {
      "mcpServers": {
        "containerhive": {
          "command": "ch",
          "args": [
            "mcp",
            "--project",
            "${workspace}"
          ]
        }
      }
    }
    ```

## Tools

### list_images

List all images in the ContainerHive project.

**Parameters:** none

**Returns:** array of images with name, description, tags, variants, versions, and platforms.

### get_image

Get full configuration details for a specific image.

**Parameters:**

- `name` (string, required): name of the image

**Returns:** image configuration including tags, variants, versions, build args, depends_on, and platforms. The result
excludes secrets.

### get_dependencies

Get build dependencies for an image.

**Parameters:**

- `name` (string, required): name of the image
- `direction` (string, required): "forward" for dependencies, "reverse" for dependents

**Returns:** ordered array of image names.

### get_image_schema

Get the JSON schema for image.yml configuration files.

**Parameters:** none

**Returns:** a JSON schema string.

### get_hive_schema

Get the JSON schema for hive.yml configuration files.

**Parameters:** none

**Returns:** a JSON schema string.

### add_image

Create a new image directory with a stub Dockerfile and image.yml.

**Parameters:**

- `name` (string, required): name of the image to create
- `description` (string, required): description of the image
- `base_tag` (string, required): base Docker tag (for example, ubuntu:22.04)
- `dockerfile_content` (string, optional): custom Dockerfile content

**Returns:** a confirmation message.

### add_image_variant

Add a new variant to an existing image with a stub Dockerfile.

**Parameters:**

- `image_name` (string, required): name of the image to add the variant to
- `variant_name` (string, required): name of the variant
- `tag_suffix` (string, required): suffix to append to tags (for example, -slim)
- `versions` (object, optional): version overrides for this variant
- `build_args` (object, optional): build args for this variant

**Returns:** a confirmation message.

### search_documentation

Search ContainerHive documentation by query text.

**Parameters:**

- `query` (string, required): search query text
- `limit` (integer, optional): maximum results to return (default 10)

**Returns:** array of results with title, path, and excerpt.

### get_documentation

Fetch full documentation page content by path.

**Parameters:**

- `path` (string, required): path to the documentation page (for example, `index.html`, `usage/mcp.html`)

**Returns:** object with `title`, `url` (GitHub link), and full `content` (markdown).

## Resources

### `image://schema`

JSON schema for image.yml configuration files.

### `project://schema`

JSON schema for hive.yml configuration files.

### `project://config`

The project's hive.yml configuration.

### `image://{name}`

Image configuration file for a specific image. Use `{name}` as a URI template parameter.