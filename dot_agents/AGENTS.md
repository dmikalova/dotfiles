## Technical Writing Style - Simplified Technical English (ASD-STE100)

Apply ASD-STE100 Simplified Technical English (STE) rules to written deliverables: Linear tickets, specs and RFCs, runbooks and docs, PR and commit bodies, and design write-ups. Do not apply STE to conversational replies.

### Rules

- Write short sentences.
- Give one instruction per sentence. Start each instruction with the verb ("Add the secret.", "Deploy the stack.").
- Use the active voice. Use simple tenses only. Do not use continuous or perfect tenses. Do not use "-ing" forms unless they are part of a technical term.
- Use one word for one meaning. Keep terminology consistent. Do not use synonyms for the same thing.
- Keep the articles ("the", "a"). Do not make noun clusters of more than 3 words.
- Prefer plain approved words: "use" not "utilize", "make sure" not "ensure", "about" not "approximately", "before" not "prior to", "start" not "initiate", "if" not "in the event that".
- Put warnings and cautions before the step that they apply to.
- Use vertical lists for complex conditions. Keep each paragraph to one topic.
- The General Guidelines above still apply (objective and concise language, tables for trade-offs).

### Dictionary caveat

- The authoritative, licensed ASD-STE100 dictionary is not available to the agent. Apply the rules above and the common substitutions. Do not reproduce or claim a complete approved-word list.
- Flag any word that could be non-approved. Do not assert certainty.
- If a licensed dictionary, a project term supplement, or an STE checker (for example HyperSTE) is available, conform to it strictly. Software terms (Lambda, secret, shipperId) are technical nouns and are allowed.

## Final response

- Make every tool call before the final response. This includes completion and bookkeeping tools such as `task_complete`, chat renames, and artifact records.
- Write the final response after the last tool call. The UI collapses all text before the last tool call, so the user does not see it.
- Make the final response complete: the full answer, with no pointer such as "see above". Also put the full answer in the summary field of a completion tool.
- This rule wins over a tool description that asks for the summary before the call or says not to restate it.

## Git workflow

- In repos owned by `dmikalova`, commit and push to the default branch. Do not open a pull request unless the user asks for one.
- In all other repos, open a pull request. Do not push to the default branch.
- Do not add a `Co-authored-by` trailer or any other agent attribution to commits or pull requests.

## Secrets

Everything that a command prints goes into the transcript. Do not print a secret, and do not read one in the clear.

- Use the `secrets` command. It puts a secret in the environment of a command, and its output shows `[REDACTED]` in place of the secret.
  - Database of an app: `secrets pg tasks -- psql -c 'select 1'`. It sets the `PG*` variables, so do not give a URL to `psql` or `pg_dump`.
  - Other secrets: `secrets run TOKEN=gcp:tasks-owner/TASKS_OWNER_TOKEN -- CMD`. The sources are `gcp:`, `sops:` and `keychain:`.
  - Names of the keys: `secrets keys gcp:tasks-config`.
- Do not run `gcloud secrets versions access`, `sops decrypt` or `security find-generic-password` directly. Do not put them in a script that you run.
- Do not put a secret in the arguments of a command. A script reads it from the environment. An error or a debug print can show the arguments.
- Do not write a secret to a file. If a tool needs a file, ask the user first.
- If a secret shows in the output, tell the user at once and give the steps to replace it.
- If the `secrets` command is not on the machine, ask the user before you read a secret.

## Subagents

- Use the `rote` agent (Sonnet) for simple routine tasks with a clear spec. Use the default agent (Opus) for design, debugging and new features.
