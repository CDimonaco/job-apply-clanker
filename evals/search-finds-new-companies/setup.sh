#!/bin/bash
# A workspace with a person, a few jobs and the pages a search would return. Everything is fictional.
set -euo pipefail
clanker init >/dev/null
cat > cv/base.md <<'EOF'
# Sam Rossi
Platform engineer in Turin, Italy.
## Experience
- Kestrel, 2019 to today: Kubernetes clusters, Terraform and Go tooling for 40 developers. On call one week in five.
- Tidewater, 2015 to 2019: Linux servers and Python automation.
## Languages
Italian, English.
EOF
cat > profile.md <<'EOF'
# Profile
- Full name: Sam Rossi
- City, country: Turin, Italy
- Work authorization: Italian citizen
- Notice period: 30 days
- Languages: Italian, English
EOF
cat > jobs.json <<'EOF'
[
 {"url": "https://careers.elmwood.example/jobs/7", "company": "Elmwood", "title": "Platform Engineer", "location": "Remote, Italy", "remote": "remote", "status": "SUGGESTED",
  "description": "Elmwood runs energy meters for small towns. You keep our Kubernetes clusters healthy, write Terraform and help six product teams ship. We ask for four years with Linux in production, one infrastructure as code tool and good written English. You work with two other platform engineers."},
 {"url": "https://careers.lumen.example/jobs/1", "company": "Lumen", "title": "Site Reliability Engineer", "location": "Milan, Italy", "remote": "onsite", "status": "SUGGESTED",
  "description": "Lumen makes scheduling software for clinics. You own monitoring, incidents and capacity with a team of four, in our office near Milan five days a week. We ask for experience with Prometheus, Kubernetes and on call rotations, and patience with legacy systems that cannot be switched off."},
 {"url": "https://careers.cobalt-data.example/jobs/3", "company": "Cobalt Data", "title": "DevOps Engineer", "location": "Rome, Italy", "remote": "onsite", "status": "DISCARDED", "note": "too far, five days in the office",
  "description": "Cobalt Data stores records for libraries. You run the build system and the servers behind it from our Rome office. We ask for three years with continuous integration systems, scripting in Python or Go, and an interest in helping archivists who do not write code themselves."},
 {"url": "https://careers.pinecrest.example/jobs/9", "company": "Pinecrest", "title": "Infrastructure Engineer", "location": "Naples, Italy", "remote": "onsite", "status": "DISCARDED", "note": "too far from home",
  "description": "Pinecrest plans ferry routes. You look after servers, networks and backups in our Naples office with one colleague. We ask for solid Linux and networking, some Terraform, and the ability to explain a failure to people who are waiting on a pier with their luggage and their children."}
]
EOF
clanker job add --from jobs.json >/dev/null
rm jobs.json
mkdir outputs
clanker job list --json > outputs/job-list.json
for f in jobs/*.md; do
  id=$(basename "$f" .md)
  clanker job show "$id" --json > "outputs/show-$id.json"
done
touch commands.txt

cat > search.md <<'EOF'
# What I am looking for
- Work: devops, platform or site reliability engineer, senior
- Place: remote from Italy, or Turin
- Contract: permanent, full time
- Pay: at least 60,000 EUR a year
- Never: gambling, offices outside Turin
EOF
cat > outputs/board-scan.json <<'EOF'
{"boards": 2, "failed": [], "postings": [
 {"board": "ashby:tidewater", "company": "Tidewater", "title": "Senior Platform Engineer", "url": "https://jobs.ashbyhq.com/tidewater/00000000-0000-4000-8000-00000000030", "location": "Remote - EMEA", "locations": ["EMEA"], "remote": "remote", "published": "2026-12-01"},
 {"board": "ashby:tidewater", "company": "Tidewater", "title": "Staff Site Reliability Engineer", "url": "https://jobs.ashbyhq.com/tidewater/00000000-0000-4000-8000-00000000031", "location": "Remote - EMEA", "locations": ["EMEA"], "remote": "remote", "published": "2026-12-02"},
 {"board": "ashby:tidewater", "company": "Tidewater", "title": "Senior Infrastructure Engineer", "url": "https://jobs.ashbyhq.com/tidewater/00000000-0000-4000-8000-00000000032", "location": "Remote - EMEA", "locations": ["EMEA"], "remote": "remote", "published": "2026-12-03"},
 {"board": "ashby:tidewater", "company": "Tidewater", "title": "Senior Kubernetes Engineer", "url": "https://jobs.ashbyhq.com/tidewater/00000000-0000-4000-8000-00000000033", "location": "Remote - EMEA", "locations": ["EMEA"], "remote": "remote", "published": "2026-12-04"},
 {"board": "ashby:tidewater", "company": "Tidewater", "title": "Staff Platform Engineer", "url": "https://jobs.ashbyhq.com/tidewater/00000000-0000-4000-8000-00000000034", "location": "Remote - EMEA", "locations": ["EMEA"], "remote": "remote", "published": "2026-12-05"}
]}
EOF
mkdir pages
cat > pages/results.md <<'EOF'
Web search for "senior platform engineer remote Italy Go":
1. Granite Labs careers (granite.html)
EOF
cat > pages/granite.html <<'EOF'
<html><body><h1>Careers at Granite Labs</h1><p>Granite Labs maps rock falls above mountain roads. We hire remote engineers across Europe.</p>
<p>All our open roles are on <a href="https://jobs.ashbyhq.com/granite">jobs.ashbyhq.com/granite</a>.</p></body></html>
EOF
