# Development Task Board

This board turns the 5-day plan files into executable work packets.
Use one packet per owner, with a single acceptance target and one evidence artifact.

## Board Rules
- One owner per packet.
- One primary evidence artifact per packet.
- No packet closes without a linked 5-day block.
- Security, QA, and Performance review every phase exit.

## Epic Map

| Epic | Day Blocks | Lead Domain |
|---|---|---|
| Foundation | 1-5, 6-10 | PM + DevOps + Backend |
| Data Core | 11-15, 16-20 | Database + Backend |
| RAG Core | 21-25, 26-30 | AI + Backend |
| Chat MVP | 31-35, 36-40 | Backend + Frontend |
| Voice Layer | 41-45, 46-50 | AI + Backend + Frontend |
| Visual Layer | 51-55, 56-60 | AI + Frontend |
| Multimodal Sync | 61-65, 66-70 | Backend + DevOps |
| Load and QA | 71-75, 76-80 | Performance + QA |
| Hardening | 81-85, 86-90 | Performance + Security |
| Compliance and Cost | 91-95, 96-100 | Security + Performance |
| Reliability | 101-105, 106-110 | DevOps + Security |
| Final Readiness | 111-115, 116-120 | QA + Product |
| Deployment | 121-125, 126-130 | DevOps + QA |
| Monitoring | 131-135, 136-140 | DevOps + Data |
| Enterprise | 141-145, 146-150 | Backend + Support |
| Continuous Improvement | 151-155, 156-160 | Product + All Domains |

## Work Packet Format

Use this structure for each packet:

| Field | Rule |
|---|---|
| Title | 3-7 words, action-oriented |
| Owner | One domain head only |
| Inputs | Up to 5 required dependencies |
| Done | Clear exit condition and measurable evidence |
| Gate | QA, Security, or Performance if applicable |

## Current Board Starter Pack

| Packet | Owner | Evidence |
|---|---|---|
| Scope freeze | PM | Signed scope note |
| Repo governance | DevOps | Branch and label rules |
| Service inventory | Backend | Service map |
| Secret policy | Security | Env and access checklist |
| Kickoff approval | PM + Leads | Signed kickoff pack |