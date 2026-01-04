# Asteroid Blues
A local, fast, and lightweight LLM assistant written in GO.

AB uses chromen + ollama to build a vector index on top of your files, which can be used as context for the llm.


## Required Models
Install the llm and emedding model using ollama (about 5GB):
- `ollama pull nomic-embed-text`
- `ollama pull llama2-uncensored:7b`

Other models can also be used, as long as config.json is adjusted accordingly.


## Usage
1. Enter your model names and filepaths in config.json
2. Run the binary initially with `./asteroid-blues -b`. The `-b` flag stands for "build", which will start indexing the files in the specified location

After the initial build you can leave away the `-b` flag when running.

In the chat:
- `/c` to toggle "use context" [off/on]
- `/q` to quit


## TODOs
- UX: add loading icon when generting response
    - try out different models for tradeoff speed vs. quality
- optmize context window size and topN retrieved
- implement agentic behaviour for retrieval: Index query != user query but the model generates it based on what _it needs_ to answer the user
- add a command "/n" to create a new conversation (i.e. clear memory)
- add the llms own persistant memory about the user (name, preferences etc.)
- add smart internet context (to keep knowledge up to date)