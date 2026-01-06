# Asteroid Blues
A local, fast, and lightweight LLM assistant written in GO.

AB uses chromem-go + ollama to build a vector index on top of your local notes, which can be used as context for the llm.


## Models and configuration
Install the llm and emedding model using ollama (about 5GB):
- `ollama pull nomic-embed-text`
- `ollama pull ministral-3:8b`

Other models can also be used, as long as **config.json** is adjusted accordingly.

```
{
  "chat_model": # model that generates responses
  "embed_model": # model that embeds documents and queries
  "obsidian_dir": # path to your obisidian notes, starting with "~"
  "vector_store_path": "~/.asteroid-blues/vectors", # where to save the vector store
  
  # hyperparameters
  "chunk_size": 500, # number of tokens per embedding chunk
  "n_context_documents": 4, # max. number of context documents retrieved per query
  "context_window" #TODO:
}
``` 


## Usage
Run the binary initially with `./asteroid-blues -b`. The `-b` flag stands for "build", which will start indexing the files in the specified location

After the initial build you can leave away the `-b` flag when running.

In the chat:
- `/c` to toggle "use context" [off/on] (on by default)
- `/q` to quit


## TODOs

- Note Context: 
    - sort context by date modified
    - implement agentic behaviour for retrieval. Ask the model to generate the search query based on what _it needs_ to answer the user
    - support multiple context directories in config.json

- UX: 
    - add loading icon when generting response
    - add a command "/n" to create a new conversation (i.e. clear memory)
    - open webUI

- Hyperparameters
    - optimize context window size and topN retrieved

- Tool calling:
    - web browser (to keep knowledge up to date)
    - persistant memory (to remember important facts about the user)
    - access to current time & date
    