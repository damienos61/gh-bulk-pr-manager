#!/bin/bash
set -e

# Couleurs pour le terminal
BLUE='\033[0;34m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${BLUE}🧪 Creating test environment for gh-bulk-pr-manager...${NC}"

# Création d'un répertoire temporaire unique
TEST_DIR=$(mktemp -d -t gh-bulk-test-XXXXXX)
cd "$TEST_DIR"

echo -e "📁 Working directory: ${YELLOW}$TEST_DIR${NC}"

# 1. Initialisation d'un faux dépôt Git local
echo "🔄 Initializing local git repository..."
mkdir test-repo && cd test-repo
git init -q
git config user.email "test@example.com"
git config user.name "Test User"

# Premier commit
echo "# Test Repository" > README.md
echo "package main" > main.go
git add .
git commit -m "Initial commit" -q

# 2. Création de branches pour simuler des PRs
echo "🌿 Creating 20 test branches..."
for i in $(seq 1 20); do
    git checkout -b "feature/test-$i" main -q
    echo "// Changes for feature $i" >> "feature_$i.go"
    git add .
    git commit -m "Implement feature $i" -q
    git checkout main -q
done

# 3. Création du serveur Mock GitHub (Python)
echo "🤖 Creating advanced mock GitHub API server..."
cat > mock_github.py << 'EOF'
#!/usr/bin/env python3
import json
import sys
from http.server import HTTPServer, BaseHTTPRequestHandler

class MockGitHubHandler(BaseHTTPRequestHandler):
    def _set_headers(self, status=200):
        self.send_response(status)
        self.send_header('Content-Type', 'application/json')
        self.end_headers()

    def do_GET(self):
        # Endpoint: List Pull Requests
        if "/repos/owner/repo/pulls" in self.path:
            self._set_headers()
            prs = []
            for i in range(1, 21):
                # Logique de labels variés pour tester les filtres
                labels = [{"name": "feature"}] if i % 2 == 0 else [{"name": "bug"}]
                if i % 3 == 0: labels.append({"name": "ready-to-merge"})
                if i % 10 == 0: labels.append({"name": "wip"})

                prs.append({
                    "number": i,
                    "title": f"Feature {i} - Fix for issue {100+i}",
                    "state": "open",
                    "user": {"login": f"dev-user-{i%3}"},
                    "labels": labels,
                    "assignees": [{"login": "boss"}] if i % 5 == 0 else [],
                    "created_at": f"2026-01-{i:02d}T10:00:00Z",
                    "updated_at": f"2026-02-01T12:00:00Z",
                    "merged": False,
                    "draft": i % 7 == 0,
                    "base": {"ref": "main"},
                    "head": {"ref": f"feature/test-{i}"}
                })
            self.wfile.write(json.dumps(prs).encode())
        else:
            self._set_headers(404)

    def do_POST(self):
        # Simulation Merge ou Labels
        content_length = int(self.headers['Content-Length'])
        post_data = self.rfile.read(content_length)
        
        if "/merge" in self.path:
            print(f"✅ [MOCK API] PR Merged: {self.path}")
            self._set_headers(200)
            self.wfile.write(json.dumps({"sha": "abcdef123456", "merged": True}).encode())
        elif "/labels" in self.path:
            print(f"🏷️ [MOCK API] Labels updated: {post_data.decode()}")
            self._set_headers(200)
        else:
            self._set_headers(404)

if __name__ == "__main__":
    port = 9999
    print(f"🚀 Mock GitHub server running on http://localhost:{port}")
    try:
        HTTPServer(('localhost', port), MockGitHubHandler).serve_forever()
    except KeyboardInterrupt:
        pass
EOF

chmod +x mock_github.py

# 4. Création d'un fichier de configuration local
echo "⚙️ Creating test-specific configuration..."
cat > test_config.yaml << EOF
default_repo: "owner/repo"
github_token: "mock-token-123"
max_workers: 2
dry_run_by_default: false
default_labels:
  bug: "🐛"
  feature: "✨"
EOF

echo -e "\n${GREEN}✅ Test setup complete!${NC}"
echo -e "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "${YELLOW}1. Start the Mock API:${NC}"
echo -e "   cd $TEST_DIR/test-repo && ./mock_github.py"
echo ""
echo -e "${YELLOW}2. In another terminal, run your tool against the mock:${NC}"
echo -e "   export GITHUB_API_URL=http://localhost:9999"
echo -e "   gh-bulk-pr list --config $TEST_DIR/test-repo/test_config.yaml"
echo ""
echo -e "${YELLOW}3. Test filtering (Author):${NC}"
echo -e "   gh-bulk-pr list --filters \"author:dev-user-1\""
echo -e "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo -e "Cleanup command: ${RED}rm -rf $TEST_DIR${NC}"