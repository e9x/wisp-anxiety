# Wisp Anxiety

<img src="anxiety_xd_slop.jpg" width="450">

**A cute little stress-test tool for the Wisp protocol**  
*(that will make your server feel the same existential dread as the red guy in the diagram)*

---

## ⚠️ DISCLAIMER (seriously, read this or the anxiety becomes real)

**STRICTLY FOR EDUCATIONAL PURPOSES.**

This tool is designed and provided strictly for educational purposes and for testing your own local networking configurations.  
**You are ONLY permitted to use this application to test local wisp servers that you personally own or have explicit authorization to test.**

The author claims **no liability** for any damages, legal repercussions, or negative consequences resulting from the use or misuse of this software. By downloading and running this tool, you accept full responsibility for your actions and agree to use it exclusively in legally permissible and ethical environments.

*(TLDR: ensure you explicitly own the systems you test on.)*

---

## How It Works (or: "How To Induce Server Anxiety")

[Wisp](https://github.com/MercuryWorkshop/wisp-protocol) is a lightweight protocol designed to multiplex multiple TCP and UDP sockets over a single WebSocket connection.

This tool is the digital equivalent of the **ANXIETY** character in the diagram above.  
It connects once... then immediately starts rapidly transmitting `0x01 CONNECT` packets like it's having a full-blown panic attack, opening stream after stream after stream while screaming into the void.

It’s perfect for:
- Finding out exactly how many concurrent connections your Wisp server can handle before it begins struggling
- Testing rate limits, resource exhaustion, and backend connection pooling under "I am not okay" conditions
- Inducing mild-to-severe anxiety in anyone watching the logs

---

## As-Is and No Support (We Are All Just Vibing)

This software is provided **"as-is"** and without any warranty of any kind, express or implied.  

**No support is provided** for setting up, running, or troubleshooting this tool.  

If it breaks your server, your heart, or your will to live - that’s between you and the diagram.  

We are not responsible for the emotional damage caused by watching your server’s connection count skyrocket while the red guy in the corner starts sweating harder than you are.

**Now go forth and make something panic.**  
(Preferably a server you own. Preferably not yours at 3am.)

## License

This project is licensed under the **ISC License**.
