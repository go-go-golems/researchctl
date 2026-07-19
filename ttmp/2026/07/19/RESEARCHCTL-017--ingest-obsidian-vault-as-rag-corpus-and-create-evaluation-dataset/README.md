# Ingest Obsidian vault as RAG corpus and create evaluation dataset

This is the document workspace for ticket RESEARCHCTL-017.

## Structure

- **design/**: Design documents and architecture notes
- **reference/**: Reference documentation and API contracts
- **playbooks/**: Operational playbooks and procedures
- **scripts/**: Utility scripts and automation
- **sources/**: External sources and imported documents
- **various/**: Scratch or meeting notes, working notes
- **archive/**: Optional space for deprecated or reference-only artifacts

## Getting Started

Use docmgr commands to manage this workspace:

- Add documents: `docmgr doc add --ticket RESEARCHCTL-017 --doc-type design-doc --title "My Design"`
- Import sources: `docmgr import file --ticket RESEARCHCTL-017 --file /path/to/doc.md`
- Update metadata: `docmgr meta update --ticket RESEARCHCTL-017 --field Status --value review`
