# Asteroid Blues
A local, fast, and lightweight LLM assistant written in GO.

AB uses chromenDB + ollama to build a vector index on top of your files, which can be used as context for the llm.

## Required Models
Install the llm and emedding model using ollama (about 5GB):
- `ollama pull nomic-embed-text`
- `ollama pull llama2-uncensored:7b`

Other models can also be used, as long as config.json is adjusted accordingly.
