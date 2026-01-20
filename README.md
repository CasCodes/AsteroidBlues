# Asteroid Blues
A local, fast, and lightweight LLM assistant written in GO.

AB uses chromem-go + ollama to build a vector index on top of your local .md and .txt notes, which can be used as context for the llm.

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
}
``` 


## Usage
NOTE: Make sure OLLAMA is running locally

Run the binary initially with `./asteroid-blues -b`. The `-b` flag stands for "build", which will start indexing the files in the specified location.

After the initial build you can leave away the `-b` flag when running.

In the chat:
- `/c` to toggle "use context" [off/on] (on by default)
- `/q` to quit


## TODOs

- Note Context: 
    - better, faster vector search (retrieval quality is trash rn)
    - build reranker e.g. like cross encoder (fetch more & rerank to top n)
    - support multiple context directories in config.json
    - come up with an algorithm to compress context text (reduce to keywords instead of just appending it? Or encode to hex?)
    - Smart rebuild for vector store: only add new notes
        - have command b (smart) and bf (build force = everything)

- UX: 
    - add loading icon when generting response
    - add a command "/n" to create a new conversation (i.e. clear memory)
    - open webUI

- Tool calling:
    - web browser (to keep knowledge up to date)
    - persistant memory (to remember important facts about the user)
    - access to current time & date
    - add explicit file name search
    - email read access
    - add capability to create .md files
    

- AGI
    - let llm modify its own code