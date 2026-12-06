package mcprouter

const (
	GUIDE_URI  = "diary://guide"
	SCHEMA_URI = "diary://schema"
)

const DOCUMENTATION = `# Digital Diary MCP Guide

## Purpose and resources

This server manages one private JSON diary document per existing account. It is available over Streamable HTTP at ` + "`/mcp`" + `. Read this guide through ` + "`diary_get_documentation`" + ` or ` + "`diary://guide`" + `. The machine-readable complete document contract is ` + "`diary://schema`" + ` (JSON Schema draft 2020-12).

There is no registration, password reset, or account administration tool. Accounts are registered through the existing application.

## Required workflow

1. Read this guide and ` + "`diary://schema`" + ` before making changes.
2. Call ` + "`diary_login`" + ` with ` + "`login`" + ` and ` + "`password`" + `. Save the returned ` + "`access_token`" + ` in memory. ` + "`token_type`" + ` is ` + "`Bearer`" + `; ` + "`expires_in`" + ` is the lifetime in seconds.
3. Pass that token as the ` + "`access_token`" + ` argument of every other data tool. Never put a JWT in a URL, query string, resource URI, title, note, or log. Call login again after expiry.
4. Call ` + "`diary_get_state`" + ` to inspect the document and obtain its opaque ` + "`version`" + `. Never invent an update version.
5. Prefer task/goal tools for planning edits. Use ` + "`diary_replace_state`" + ` for every other section or coordinated multi-section edits.

Login and documentation are public. All state and planning tools require a valid, unexpired HS256 JWT issued by this server. A token determines the account; there is no user ID argument. Credentials and tokens are never included in errors.

## Shared formats

- Dates are real calendar dates formatted ` + "`YYYY-MM-DD`" + `, for example ` + "`2026-12-05`" + `. Years before 1000 are rejected.
- Times are 24-hour ` + "`HH:MM`" + ` values from ` + "`00:00`" + ` through ` + "`23:59`" + `. Empty task/goal date-time fields have the specific meanings below.
- Categories are exactly ` + "`study`" + `, ` + "`work`" + `, ` + "`creative`" + `, ` + "`voice`" + `, ` + "`training`" + `, ` + "`home`" + `, ` + "`other`" + `.
- Required titles and IDs must contain non-whitespace text. IDs within each entity list must be unique. JSON numbers must be integers where the schema says integer.
- State is JSON, not Markdown. Unknown extra properties are preserved by full replacement, but known fields must obey the schema and validation rules.

## Tool reference

### Public tools

- ` + "`diary_get_documentation({})`" + `: returns this Markdown guide as text. Read-only.
- ` + "`diary_login({login,password})`" + `: returns ` + "`{access_token,token_type,expires_in}`" + `. Wrong or malformed credentials produce ` + "`invalid_credentials`" + ` without revealing which field failed.

### Complete state

- ` + "`diary_get_state({access_token})`" + `: returns ` + "`{exists,state,version}`" + `. If no document exists, returns ` + "`exists=false`" + `, ` + "`state=null`" + `, and ` + "`version=0`" + `.
- ` + "`diary_replace_state({access_token,state,expected_version})`" + `: validates and atomically replaces the entire document. Returns ` + "`{state,version}`" + `, where version is new. Use ` + "`expected_version=0`" + ` only when creating a missing state. Otherwise use the latest version returned by get or a mutation. A stale version returns ` + "`conflict`" + ` and changes nothing. This tool manages ideas, journal, habits, rewards, focus, words, writing, projects, books, vocal, and every other field.

### Tasks

Task fields are ` + "`id,title,category,date,time,end,kind,done,note`" + ` plus optional ` + "`externalId,duration,platform`" + `. ` + "`kind`" + ` is ` + "`flex`" + ` or ` + "`fixed`" + `. Flex tasks must have empty ` + "`time`" + ` and ` + "`end`" + `. Fixed tasks may have empty times; if ` + "`end`" + ` is set, ` + "`time`" + ` is required and end must be later. ` + "`duration`" + ` is 0..1440 minutes. ` + "`platform`" + ` is empty, YouTube, Instagram, Telegram, or TikTok. ` + "`externalId`" + ` must be non-empty when supplied.

- ` + "`diary_list_tasks({access_token,date?,category?,done?})`" + `: returns ` + "`{tasks,version}`" + `. Filters are optional and combined with AND. ` + "`done=false`" + ` explicitly selects unfinished tasks. Missing state returns an empty list and version 0.
- ` + "`diary_create_task({access_token,task})`" + `: returns ` + "`{task,version}`" + `. Omit ` + "`task.id`" + ` to generate a cryptographically random UUID. Defaults: kind=flex, time/end/note empty, done=false. Missing state is initialized to the minimal document described below.
- ` + "`diary_update_task({access_token,task_id,task})`" + `: fully replaces that task and returns ` + "`{task,version}`" + `. Fields are not merged with the old entity; omitted defaultable fields receive create defaults. If ` + "`task.id`" + ` is present it must equal task_id; if omitted it is set to task_id. Missing task returns ` + "`not_found`" + `.
- ` + "`diary_delete_task({access_token,task_id})`" + `: returns ` + "`{id,version}`" + `. Deletion is deliberately not cascading: goal steps keep their taskId and no other entity changes. Missing state or task returns ` + "`not_found`" + `.

### Goals and steps

Goal fields are ` + "`id,title,category,deadline,start,steps`" + `. Deadline and start are either valid dates or empty strings; start cannot be after deadline. A goal always has a steps array. Step fields are ` + "`id,title,done`" + ` plus optional ` + "`taskId`" + `. Step IDs must be unique within their goal. A supplied taskId must be non-empty, but it is an informational reference and is not required to point to an existing task.

- ` + "`diary_list_goals({access_token,category?})`" + `: returns ` + "`{goals,version}`" + `. Missing state returns an empty list and version 0.
- ` + "`diary_create_goal({access_token,goal})`" + `: returns ` + "`{goal,version}`" + `. Missing goal and step IDs are generated as cryptographically random UUIDs. Deadline/start default to empty; step done defaults to false. Missing state is initialized minimally.
- ` + "`diary_update_goal({access_token,goal_id,goal})`" + `: fully replaces the goal and all steps and returns ` + "`{goal,version}`" + `. Preserve existing step IDs when editing existing steps. Missing step IDs are generated so the replacement remains valid. If ` + "`goal.id`" + ` is present it must equal goal_id; if omitted it is set to goal_id.
- ` + "`diary_delete_goal({access_token,goal_id})`" + `: returns ` + "`{id,version}`" + `. It never deletes tasks referenced by steps or changes other entities.

Task and goal mutations use load-modify-validate-compare-and-swap with a bounded retry. They therefore preserve unrelated changes made concurrently by the browser or another MCP client. A mutation that exhausts retries returns ` + "`conflict`" + `; get fresh state and retry intentionally.

### Calendar (CalDAV)

Each account may connect exactly one external CalDAV calendar. The connection (URL, username, password, calendar collection path) is stored server-side; the password is encrypted at rest and is never returned by any tool. Calendar tools never modify the diary document, and diary tools never touch the calendar.

An event occurrence is ` + "`{uid,summary,description,location,status,allDay,start,end,recurrenceId,recurrenceRule}`" + `. ` + "`allDay`" + ` events use ` + "`YYYY-MM-DD`" + ` strings for ` + "`start`" + ` and exclusive ` + "`end`" + `; timed events use RFC 3339 UTC instants. Recurring events are expanded into their occurrences inside the requested window, each carrying the master ` + "`uid`" + ` and its own ` + "`recurrenceId`" + `. Editing or deleting a recurring event by ` + "`uid`" + ` always affects the whole series.

- ` + "`calendar_get_settings({access_token})`" + `: returns ` + "`{configured,url,username,calendar_path}`" + `, or ` + "`configured=false`" + ` when no calendar is connected.
- ` + "`calendar_set_settings({access_token,url,username?,password?,calendar_path?})`" + `: probes the server, stores the connection, and returns ` + "`{configured,calendars:[{path,name,readOnly}]}`" + `. ` + "`url`" + ` may be the server root, a principal URL, or a calendar collection URL; without ` + "`calendar_path`" + ` the first writable calendar is selected.
- ` + "`calendar_list_events({access_token,start,end,timezone?})`" + `: returns ` + "`{events,count}`" + ` for the exclusive window [start,end). Bounds are ` + "`YYYY-MM-DD`" + ` dates or ISO datetimes; ` + "`timezone`" + ` (IANA name, for example ` + "`Europe/Moscow`" + `) interprets date-only bounds and defaults to UTC. Windows are limited to 370 days.
- ` + "`calendar_create_event({access_token,event,timezone?})`" + `: stores ` + "`{summary,start,end?,allDay?,description?,location?}`" + ` and returns ` + "`{event}`" + `. Without ` + "`end`" + ` the event lasts one hour, or one day when ` + "`allDay`" + `. For all-day events pass ` + "`YYYY-MM-DD`" + ` bounds.
- ` + "`calendar_update_event({access_token,uid,summary?,start?,end?,allDay?,description?,location?,timezone?})`" + `: merges provided fields into the stored event. Omitted fields keep their values; empty ` + "`description`" + `/` + "`location`" + ` clear them; a moved start keeps the duration unless ` + "`end`" + ` is also provided. Returns ` + "`{event}`" + `.
- ` + "`calendar_delete_event({access_token,uid})`" + `: deletes the event and returns ` + "`{uid}`" + `.

Additional error codes: ` + "`calendar_not_configured`" + ` (connect a calendar first with ` + "`calendar_set_settings`" + `) and ` + "`calendar_unavailable`" + ` (the CalDAV server is unreachable, rejected the credentials, or exposed no calendar). The connected calendar is external state: events created here appear in the user's other calendar applications.

## Complete state model

The minimal new document is:

` + "```json" + `
{"version":1,"tasks":[],"ideas":[],"goals":[],"journal":{},"vocal":null}
` + "```" + `

The document-level ` + "`version`" + ` is the frontend schema version and must remain the integer 1. It is different from the opaque top-level response/mutation concurrency version.

Required sections:

- ` + "`tasks`" + `: array of tasks described above.
- ` + "`ideas`" + `: array of ` + "`{id,title,tag,note}`" + `; id, title, and tag are non-empty, note is a string.
- ` + "`goals`" + `: array of goals described above.
- ` + "`journal`" + `: object keyed by date. Every entry requires ` + "`energy`" + ` and ` + "`mood`" + ` (null or integer 1..5), and strings ` + "`focus`" + ` and ` + "`reflection`" + `. Optional: ` + "`water`" + ` integer 0..8, ` + "`rest`" + ` and ` + "`cycleStart`" + ` booleans, ` + "`meals`" + ` object containing only breakfast/lunch/dinner/snack string values, and ` + "`symptoms`" + ` array of non-empty strings.
- ` + "`vocal`" + `: null or ` + "`{weekday,time,end}`" + `. Weekday is integer 0..6, time is HH:MM, end is empty or a later HH:MM.

Optional sections:

- ` + "`reward`" + `: legacy ` + "`{title,price}`" + ` with non-empty title and positive safe integer price.
- ` + "`habits`" + `: ` + "`{id,title,marks}`" + ` array. marks maps dates to done, missed, or rest.
- ` + "`rewards`" + `: entries ` + "`{id,title,price,saved,redeemed,kind,image}`" + ` with optional ` + "`asset`" + `. price is a positive safe integer, saved is a nonnegative safe integer no greater than price, kind is item or treat, and asset is cup, sweater, yarn, or camera.
- ` + "`focusClock`" + `: ` + "`{day,category,seconds,started}`" + `; seconds and started are nonnegative safe integers.
- ` + "`focusSessions`" + `: ` + "`{id,day,category,seconds,title}`" + ` array; seconds is a nonnegative safe integer and title is a string.
- ` + "`focusCategory`" + `: one category.
- ` + "`words`" + `: object with only fr/en keys, each an array of ` + "`{id,word,meaning,topic,known}`" + `. IDs must be unique within a language; word and meaning are non-empty, topic is a string, known is boolean.
- ` + "`writing`" + `: ` + "`{id,lang,title,note}`" + ` array; lang is fr or en and all text except language is non-empty.
- ` + "`projectEntries`" + `: ` + "`{id,title,note,link,done,count,page,tab}`" + ` array with optional image,tags,asset. link is empty or absolute HTTP(S); count is a nonnegative safe integer. Valid page/tab pairs: knitting projects/plans/materials/calculator; health training/notes/templates/shopping/recipes; care favorites/notes; grow speech/history/books/creative/practice/math.
- ` + "`books`" + `: ` + "`{id,title,author,note,image,pages,status,finished}`" + ` array. pages is a nonnegative safe integer; status is reading,want,done,abandoned,recommend; finished is empty or a date.
- ` + "`bookGoal`" + `: integer 1..500.
- ` + "`speechDays`" + `: date array; ` + "`warmupOpened`" + `: date; ` + "`warmups`" + `: array of ` + "`{day,errors,tenths}`" + `, errors nonnegative and tenths a positive safe integer.
- Images in rewards, projects, and books are empty strings or base64 data URLs using JPEG, PNG, WebP, or AVIF, at most 550000 bytes of text.

The authoritative field types, numeric bounds, enum values, and nesting are in ` + "`diary://schema`" + `. Validation applies to the whole state on every mutation, not only to the changed entity.

## Optimistic concurrency and conflicts

The response ` + "`version`" + ` is an opaque int64 database timestamp. Do not compare it with the document's version=1, parse it as a date, or increment it yourself. Read-modify-write sequence: get state; change the complete document; replace with the exact expected_version returned by get. After success, use the new returned version for the next full replacement. On conflict, nothing was written: discard your optimistic write, reload, reapply only the intended change, and retry. expected_version=0 inserts only if no state exists.

## Errors

Every tool execution error has MCP ` + "`isError=true`" + ` and text containing safe JSON of the form ` + "`{\"error\":{\"code\":\"...\",\"message\":\"...\"}}`" + `. Codes:

- ` + "`unauthorized`" + `: missing, malformed, forged, or expired access token. Login again.
- ` + "`invalid_credentials`" + `: login failed. Do not retry repeatedly with guessed credentials.
- ` + "`not_found`" + `: requested task/goal does not exist, or a delete/update requires missing state.
- ` + "`invalid_state`" + `: the document or entity violates the schema or validation rules. No write occurred.
- ` + "`conflict`" + `: expected_version is stale, creation found an existing state, bounded mutation retries were exhausted, or the calendar event changed on the CalDAV server during an edit. No requested write was committed by the failed call.
- ` + "`internal`" + `: database, token issuance, or another server failure. The safe message contains no credentials or token.
- ` + "`calendar_not_configured`" + `: the account has no connected CalDAV calendar; offer ` + "`calendar_set_settings`" + `.
- ` + "`calendar_unavailable`" + `: the CalDAV server could not be reached, rejected the stored credentials, or exposed no calendar. No diary data was changed.

Malformed JSON and schema-invalid tool arguments are also tool errors; correct the argument shape shown by tools/list. Tools never require reading source code to discover their inputs.
`

const STATE_SCHEMA = `{
  "$schema":"https://json-schema.org/draft/2020-12/schema",
  "$id":"diary://schema",
  "title":"Digital Diary complete state",
  "type":"object",
  "required":["version","tasks","ideas","goals","journal","vocal"],
  "properties":{
    "version":{"const":1,"description":"Frontend document schema version; not the optimistic concurrency token."},
    "tasks":{"type":"array","items":{"$ref":"#/$defs/task"}},
    "ideas":{"type":"array","items":{"$ref":"#/$defs/idea"}},
    "goals":{"type":"array","items":{"$ref":"#/$defs/goal"}},
    "journal":{"type":"object","propertyNames":{"$ref":"#/$defs/date"},"additionalProperties":{"$ref":"#/$defs/journalEntry"}},
    "vocal":{"oneOf":[{"type":"null"},{"$ref":"#/$defs/vocal"}]},
    "reward":{"$ref":"#/$defs/reward"},
    "habits":{"type":"array","items":{"$ref":"#/$defs/habit"}},
    "rewards":{"type":"array","items":{"$ref":"#/$defs/rewardEntry"}},
    "focusClock":{"allOf":[{"$ref":"#/$defs/focus"}],"properties":{"started":{"$ref":"#/$defs/natural"}},"required":["started"]},
    "focusSessions":{"type":"array","items":{"$ref":"#/$defs/session"}},
    "focusCategory":{"$ref":"#/$defs/category"},
    "words":{"type":"object","propertyNames":{"enum":["fr","en"]},"additionalProperties":{"type":"array","items":{"$ref":"#/$defs/word"}}},
    "writing":{"type":"array","items":{"$ref":"#/$defs/writing"}},
    "projectEntries":{"type":"array","items":{"$ref":"#/$defs/project"}},
    "books":{"type":"array","items":{"$ref":"#/$defs/book"}},
    "bookGoal":{"type":"integer","minimum":1,"maximum":500},
    "speechDays":{"type":"array","items":{"$ref":"#/$defs/date"}},
    "warmupOpened":{"$ref":"#/$defs/date"},
    "warmups":{"type":"array","items":{"$ref":"#/$defs/warmup"}}
  },
  "additionalProperties":true,
  "$defs":{
    "category":{"type":"string","enum":["study","work","creative","voice","training","home","other"]},
    "date":{"type":"string","pattern":"^\\d{4}-\\d{2}-\\d{2}$","format":"date"},
    "time":{"type":"string","pattern":"^(?:[01]\\d|2[0-3]):[0-5]\\d$"},
    "optionalTime":{"oneOf":[{"const":""},{"$ref":"#/$defs/time"}]},
    "optionalDate":{"oneOf":[{"const":""},{"$ref":"#/$defs/date"}]},
    "natural":{"type":"integer","minimum":0,"maximum":9007199254740991},
    "image":{"type":"string","maxLength":550000,"description":"Empty or a JPEG/PNG/WebP/AVIF base64 data URL."},
    "task":{"type":"object","required":["id","title","category","date","time","end","kind","done","note"],"properties":{
      "id":{"type":"string","minLength":1},"title":{"type":"string","minLength":1},"category":{"$ref":"#/$defs/category"},"date":{"$ref":"#/$defs/date"},
      "time":{"$ref":"#/$defs/optionalTime"},"end":{"$ref":"#/$defs/optionalTime"},"kind":{"type":"string","enum":["flex","fixed"]},"done":{"type":"boolean"},"note":{"type":"string"},
      "externalId":{"type":"string","minLength":1},"duration":{"type":"integer","minimum":0,"maximum":1440},"platform":{"type":"string","enum":["","YouTube","Instagram","Telegram","TikTok"]}
    },"additionalProperties":true},
    "idea":{"type":"object","required":["id","title","tag","note"],"properties":{"id":{"type":"string","minLength":1},"title":{"type":"string","minLength":1},"tag":{"type":"string","minLength":1},"note":{"type":"string"}},"additionalProperties":true},
    "step":{"type":"object","required":["id","title","done"],"properties":{"id":{"type":"string","minLength":1},"title":{"type":"string","minLength":1},"done":{"type":"boolean"},"taskId":{"type":"string","minLength":1}},"additionalProperties":true},
    "goal":{"type":"object","required":["id","title","category","deadline","start","steps"],"properties":{"id":{"type":"string","minLength":1},"title":{"type":"string","minLength":1},"category":{"$ref":"#/$defs/category"},"deadline":{"$ref":"#/$defs/optionalDate"},"start":{"$ref":"#/$defs/optionalDate"},"steps":{"type":"array","items":{"$ref":"#/$defs/step"}}},"additionalProperties":true},
    "journalEntry":{"type":"object","required":["energy","mood","focus","reflection"],"properties":{
      "energy":{"oneOf":[{"type":"null"},{"type":"integer","minimum":1,"maximum":5}]},"mood":{"oneOf":[{"type":"null"},{"type":"integer","minimum":1,"maximum":5}]},
      "focus":{"type":"string"},"reflection":{"type":"string"},"water":{"type":"integer","minimum":0,"maximum":8},"rest":{"type":"boolean"},"cycleStart":{"type":"boolean"},
      "meals":{"type":"object","propertyNames":{"enum":["breakfast","lunch","dinner","snack"]},"additionalProperties":{"type":"string"}},
      "symptoms":{"type":"array","items":{"type":"string","minLength":1}}
    },"additionalProperties":true},
    "vocal":{"type":"object","required":["weekday","time","end"],"properties":{"weekday":{"type":"integer","minimum":0,"maximum":6},"time":{"$ref":"#/$defs/time"},"end":{"$ref":"#/$defs/optionalTime"}},"additionalProperties":true},
    "reward":{"type":"object","required":["title","price"],"properties":{"title":{"type":"string","minLength":1},"price":{"type":"integer","minimum":1,"maximum":9007199254740991}},"additionalProperties":true},
    "habit":{"type":"object","required":["id","title","marks"],"properties":{"id":{"type":"string","minLength":1},"title":{"type":"string","minLength":1},"marks":{"type":"object","propertyNames":{"$ref":"#/$defs/date"},"additionalProperties":{"type":"string","enum":["done","missed","rest"]}}},"additionalProperties":true},
    "rewardEntry":{"allOf":[{"$ref":"#/$defs/reward"}],"type":"object","required":["id","saved","redeemed","kind","image"],"properties":{"id":{"type":"string","minLength":1},"saved":{"$ref":"#/$defs/natural"},"redeemed":{"type":"boolean"},"kind":{"type":"string","enum":["item","treat"]},"image":{"$ref":"#/$defs/image"},"asset":{"type":"string","enum":["cup","sweater","yarn","camera"]}},"additionalProperties":true},
    "focus":{"type":"object","required":["day","category","seconds"],"properties":{"day":{"$ref":"#/$defs/date"},"category":{"$ref":"#/$defs/category"},"seconds":{"$ref":"#/$defs/natural"}},"additionalProperties":true},
    "session":{"allOf":[{"$ref":"#/$defs/focus"}],"type":"object","required":["id","title"],"properties":{"id":{"type":"string","minLength":1},"title":{"type":"string"}},"additionalProperties":true},
    "word":{"type":"object","required":["id","word","meaning","topic","known"],"properties":{"id":{"type":"string","minLength":1},"word":{"type":"string","minLength":1},"meaning":{"type":"string","minLength":1},"topic":{"type":"string"},"known":{"type":"boolean"}},"additionalProperties":true},
    "writing":{"type":"object","required":["id","lang","title","note"],"properties":{"id":{"type":"string","minLength":1},"lang":{"type":"string","enum":["fr","en"]},"title":{"type":"string","minLength":1},"note":{"type":"string","minLength":1}},"additionalProperties":true},
    "project":{"type":"object","required":["id","title","note","link","done","count","page","tab"],"properties":{"id":{"type":"string","minLength":1},"title":{"type":"string","minLength":1},"note":{"type":"string"},"link":{"type":"string","description":"Empty or an absolute HTTP(S) URL."},"done":{"type":"boolean"},"count":{"$ref":"#/$defs/natural"},"page":{"type":"string","enum":["knitting","health","care","grow"]},"tab":{"type":"string","description":"Must be a supported tab for page; see diary://guide."},"image":{"$ref":"#/$defs/image"},"tags":{"type":"string"},"asset":{"type":"string","enum":["cup","sweater","yarn","camera"]}},"additionalProperties":true},
    "book":{"type":"object","required":["id","title","author","note","image","pages","status","finished"],"properties":{"id":{"type":"string","minLength":1},"title":{"type":"string","minLength":1},"author":{"type":"string"},"note":{"type":"string"},"image":{"$ref":"#/$defs/image"},"pages":{"$ref":"#/$defs/natural"},"status":{"type":"string","enum":["reading","want","done","abandoned","recommend"]},"finished":{"$ref":"#/$defs/optionalDate"}},"additionalProperties":true},
    "warmup":{"type":"object","required":["day","errors","tenths"],"properties":{"day":{"$ref":"#/$defs/date"},"errors":{"$ref":"#/$defs/natural"},"tenths":{"type":"integer","minimum":1,"maximum":9007199254740991}},"additionalProperties":true}
  }
}`
