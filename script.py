# import requests

# token = "YOUR_GITHUB_TOKEN"
# username = "yourusernam"
# headers = {"Authorization": f"token {token}"}

# # Example: Archive all repos not updated in last 2 years
# repos = requests.get(f"https://api.github.com/users/{username}/repos?per_page=100", headers=headers).json()

# for repo in repos:
#     last_updated = repo["updated_at"]
#     name = repo["name"]
#     if "2023" not in last_updated:  # simple filter, you can adjust
#         url = f"https://api.github.com/repos/{username}/{name}"
#         response = requests.patch(url, headers=headers, json={"archived": True})
#         print(f"Archived {name} → {response.status_code}")


import requests

# 🔑 Replace with your username and token
USERNAME = ""
TOKEN = ""

headers = {"Authorization": f"token {TOKEN}"}

# Get all repos
repos = []
page = 1
while True:
    url = f"https://api.github.com/user/repos?per_page=100&page={page}"
    response = requests.get(url, headers=headers)
    data = response.json()
    if not data:
        break
    repos.extend(data)
    page += 1

# Filter unstarred repos
unstarred = [r for r in repos if r["stargazers_count"] == 0]

print(f"Found {len(unstarred)} unstarred repos.")
for repo in unstarred:
    print(f"- {repo['name']} ({repo['html_url']})")

confirm = input("\n❗ Do you really want to delete ALL these repos? (yes/no): ")
if confirm.lower() == "yes":
    for repo in unstarred:
        del_url = f"https://api.github.com/repos/{USERNAME}/{repo['name']}"
        res = requests.delete(del_url, headers=headers)
        if res.status_code == 204:
            print(f"✅ Deleted {repo['name']}")
        else:
            print(f"⚠️ Failed to delete {repo['name']} → {res.status_code} {res.text}")
else:
    print("❌ Aborted. No repos deleted.")
