# the-gpl
[![CI](https://github.com/opendroid/the-gpl/actions/workflows/ci.yml/badge.svg)](https://github.com/opendroid/the-gpl/actions/workflows/ci.yml)

Worked examples and exercises from the book
[*The Go Programming Language*](https://www.gopl.io/) by Alan A. A. Donovan and Brian W. Kernighan,
plus notes on what has changed in Go since the book, which teaches Go 1.5.
The authors' own code is at [adonovan/gopl.io](https://github.com/adonovan/gopl.io/).

The companion site, [the-gpl.com](https://the-gpl.com/), has:
- [What changed since the book](https://the-gpl.com/modern), filed under the book's chapters.
  Every example on the page is a Go test that CI runs.
- [Chapter pages](https://the-gpl.com/chapters) with a summary, key ideas, the repo's programs
  for that chapter, and idiom drills whose outputs are checked against the latest Go.
- [A Go tutor](https://the-gpl.com/ask-page), powered by Claude, that answers questions about each chapter.
- Programs from the book running live: [Lissajous](https://the-gpl.com/lis),
  [Mandelbrot](https://the-gpl.com/mandel) ([black and white](https://the-gpl.com/mandelbw)), and surfaces
  ([sinc](https://the-gpl.com/sinc), [eggs](https://the-gpl.com/egg), [valley](https://the-gpl.com/valley),
  [square](https://the-gpl.com/sq)).

The site runs on Google Cloud Run, built from this repo's `Dockerfile`.

## Running from Web
You can start a webserver and see simple web-server examples. The command is:
```shell script
$ the-gpl server --port=8080 # start a web server at port 8080.
```

## Running from CLI
Assuming, the program is installed locally as `the-gpl` you can access several methods using a CLI. 
To use autocompletion `source the-gpl-autocomplete.sh`.
Some examples are:

### Google API examples
To use the Google  _Dialogflow Agent_ and _Speech-to-text_ set up:
1. **GOOGLE_APPLICATION_CREDENTIALS** shell variable
2. Enable APIs
 
Here are commands to communicate with the Dialogflow Agent.
```shell script
$ the-gpl # Prints the help of all modules
$ the-gpl bot --project=gcp-project-id # Will do a short conversation with an agent. 
$ the-gpl bot --project=gcp-project-id --chat=true # Can send messages from stdin
$ the-gpl bot --chat=true --project=gcp-project-id --lang=en-US # Chat with an agent in en-US
```

To run live-caption speech to text first start a microphone stream on RTP port, and then use the-gpl to listen and apply STT.
```shell script
$ ffmpeg -f avfoundation -i ":1" -acodec pcm_s16le -ar 48000 -f s16le udp://localhost:9999 # macOS Start microphone streaming
$ the-gpl stt --port=9999 # Will listen to RTP stream on port 9999 for 2 minutes and transcribe in real time
```

### AI Tutor (Claude)
The `tutor` CLI command and the `/ask` web endpoint are powered by Claude. Set:
1. **ANTHROPIC_API_KEY** shell variable — required either way; used directly for local development, or as the fallback if Secret Manager is unavailable.
2. **GOOGLE_CLOUD_PROJECT** shell variable — when set, `ANTHROPIC_API_KEY` is instead read from Google Cloud Secret Manager (`projects/{project}/secrets/ANTHROPIC_API_KEY/versions/latest`). This is set automatically on Cloud Run; set it manually to test Secret Manager locally.

```shell script
$ the-gpl tutor --q="What is a goroutine?"
$ the-gpl tutor --chapter=5 --q="How does HTML traversal work?"
```

#### Answer cache
Identical questions (same text, ignoring case and extra whitespace, plus the same chapter) are served
from an answer cache instead of calling the paid API. The CLI and the website share one cache, so a
question already answered on https://the-gpl.com is free from the CLI and vice versa. When
`GOOGLE_CLOUD_PROJECT` is set and Firestore is reachable, answers persist in the `tutor_cache`
collection; otherwise the cache lives only as long as the process. The active backend is logged at
startup as `tutor: cache initialised backend=firestore|memory`.

#### Gotcha: `GOOGLE_APPLICATION_CREDENTIALS` also decides the tutor's credentials
The variable you set above for Dialogflow and Speech-to-Text selects the Application Default
Credentials for *every* Google client in the process — including the tutor's Firestore and Secret
Manager clients. If that service account lacks `roles/datastore.user` and
`roles/secretmanager.secretAccessor`, the tutor still answers correctly but silently falls back to the
in-process cache and the `ANTHROPIC_API_KEY` variable, so every run misses the shared cache and pays
for a fresh API call. Two WARN lines at startup give it away:

```
"tutor cache: firestore unreachable, falling back to memory"   err=...PermissionDenied
"anthropic key: Secret Manager read failed, trying environment" err=...denied
```

Either grant that service account the two roles:
```shell script
$ SA='serviceAccount:your-sa@your-project.iam.gserviceaccount.com'
$ gcloud projects add-iam-policy-binding your-project --member="$SA" --role='roles/datastore.user'
$ gcloud secrets add-iam-policy-binding ANTHROPIC_API_KEY --member="$SA" \
    --role='roles/secretmanager.secretAccessor' --project=your-project
```

...or bypass the key file for the tutor so ADC falls back to your user credentials
(`gcloud auth application-default login` first):
```shell script
$ env -u GOOGLE_APPLICATION_CREDENTIALS GOOGLE_CLOUD_PROJECT=your-project \
    the-gpl tutor --chapter=4 --q="What is the zero value of a nil map in Go?"
```

### Simple Examples from book
Use these commands to run utilities:
1. bits: That counts number of 1 bits in a Hex input 
2. Array examples using `mas` i.e., maps, arrays and string utilities.
3. Temperature conversions among °F, °C and K.
4. Measure disk usage in a directory using command `du`
5. Saving Lissajous gif to a file.

```shell script
$ the-gpl bits --n=0xBAD0FACE # will count 1 bits in n
$ the-gpl mas --fn=array # Tests array
$ the-gpl mas --fn=comp --n1=123 --n2=345 # Compare n1 and n2

# Temperature utilities
$ the-gpl temp --c=12 --f=12 --k=12 # Converts each value to the other two scales
$ the-gpl degrees --c=212F --k=0C # Shows 212°F in Celsius and 0°C in Kelvin

# du: Disk Usage calculates size of all files in a directory recursively, using go-routines
$ the-gpl du --dir=$HOME/gocode

# Output a Lissajous graph to -file of size 1024 pixels 20 frames and 10 cycles
$ the-gpl lissajous --file ~/Downloads/lis.gif --size=1024 --frames=20 --cycles=10
```

### Crawling Examples
These commands fetch a website and does various operations on it.
```shell script
# Parse various HTML content of sites URL
$ the-gpl parse --type=outline --site=https://www.airbnb.com # Creates a summary outline of a page
$ the-gpl parse --type=links --site=https://images.google.com #  Prints all links on a webpage
$ the-gpl parse --type=images --site=https://www.yahoo.com # Fetches image URLs in a site
$ the-gpl parse --type=pretty --site=https://www.google.com
$ the-gpl parse --type=crawl --site=https://www.google.com  --dir=/Users/guest/Downloads # Crawl pages to /Users/guest/Downloads/www.google.com 
```

### Simple Servers and Clients

```shell script
# Server-client 
$ the-gpl service --sp=clock:9999   # --sp servicePort start clock  service on port 9999
$ the-gpl client  --cp=clock:9999   # --cp clientPort start clock  client  on port 9999
$ nc localhost 9999                 # use Mac netcat 'nc' client on port 9999
$ the-gpl service --sp=reverb:9998  # --sp servicePort start reverb service on port 9998
$ the-gpl client  --cp=reverb:9998  # --cp clientPort start reverb client  on port 9998
$ the-gpl service --sp=chat:9997    # starts a chat service. Join using:
$ the-gpl client  --cp=chat:9997    # joins the chat; run it in two or more terminals
```

## Building from Local Machine

The GPL application can be built using:
1. The plain old `go install`
2. GCP Cloud run container.
3. As a docker image on [docker.com](https://hub.docker.com/r/uopendocker/the-gpl).

See [The GPL Docker](https://github.com/opendroid/the-gpl/wiki/The-GPL-Docker) wiki for docker steps,
 
 ## Mandelbrot
Here are some sample Mandelbrot fractals created.

![Color](public/images/media/mandel-color-256.png?raw=true "Color Mandelbrot Graph")
![B&W](public/images/media/mandel-bw-256.png?raw=true "Color Mandelbrot Graph")
