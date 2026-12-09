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
 {"board": "ashby:elmwood", "company": "Elmwood", "title": "Senior Site Reliability Engineer", "url": "https://jobs.ashbyhq.com/elmwood/00000000-0000-4000-8000-000000000021", "location": "Remote - EMEA", "locations": ["EMEA"], "remote": "remote", "published": "2026-12-05"},
 {"board": "ashby:elmwood", "company": "Elmwood", "title": "Junior Frontend Developer", "url": "https://jobs.ashbyhq.com/elmwood/00000000-0000-4000-8000-000000000022", "location": "Remote - EMEA", "locations": ["EMEA"], "remote": "remote", "published": "2026-12-06"},
 {"board": "greenhouse:lumen", "company": "Lumen", "title": "Staff Platform Engineer", "url": "https://job-boards.greenhouse.io/lumen/jobs/7000001", "location": "Remote, Italy", "locations": ["IT"], "remote": "remote", "published": "2026-12-04"},
 {"board": "greenhouse:lumen", "company": "Lumen", "title": "Account Executive, Italy", "url": "https://job-boards.greenhouse.io/lumen/jobs/7000002", "location": "Milan, Italy", "locations": ["IT"], "remote": "onsite", "published": "2026-12-02"}
]}
EOF
