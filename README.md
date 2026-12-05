# ansible-gcp-loadbalancer

Ansible project that deploys a small Go web app to two Google Cloud VMs and puts an Nginx load balancer in front of them.

Built during the Ansible lab of the Infra-As-Code course at IMT Atlantique. The original lab instructions are at for anyone with access to that local gitlab server
https://login-nuage.gitlab-pages.imt-atlantique.fr/cours-ansible-voting-app

## What it deploys

```
                         ┌──────────────── vm1 ────────────────┐
                         │  Nginx :80                          │
   browser ──► :80 ──────┤    /        ─► upstream "app"  ─────┼──► vm1:8080, vm2:8080
                         │    /app2/   ─► upstream "app2" ─────┼──► vm1:8081, vm2:8081
                         │  app  :8080   app2 :8081            │
                         └─────────────────────────────────────┘
                         ┌──────────────── vm2 ────────────────┐
                         │  app  :8080   app2 :8081            │
                         └─────────────────────────────────────┘
```

- **Two instances of the Go app on each VM** (inventory group `app_server`):
  - `app` on port **8080**, green page, "Hello from Ansible"
  - `app2` on port **8081**, orange page, "Hello from Ansible 2"

  Each one is compiled on the VM and runs as a systemd service.
- **Nginx on vm1** (inventory group `http_server`) listens on port **80**. It spreads traffic across both VMs: `/` goes to `app` and `/app2/` goes to `app2`.

Every page shows the hostname of the VM that served it. Refresh the page and you can watch the load balancer alternate between vm1 and vm2.

## Repository layout

```
ansible.cfg                     # points Ansible to the inventory and roles/
inventories/inventory.ini       # VM IPs, SSH user and key
app/                            # Go web app (source used by playbooks/app.yml)
playbooks/
  playbook_mkdir.yml            # first test: create /tmp/test on all hosts
  app.yml                       # deploy the app without roles
  app_role.yml                  # deploy app (8080) and app2 (8081) using the app role
  nginx_role.yml                # deploy the Nginx load balancer
  site.yml                      # entry point: app_role.yml + nginx_role.yml
roles/
  app/                          # install Go, copy and build the app, systemd service
  nginx/                        # install Nginx, generate the load balancer config
```

The app can be configured with environment variables, which the role sets from Ansible variables:

| Ansible variable | Env variable  | Default              |
|------------------|---------------|----------------------|
| `app_name`       | n/a           | `app` (service name and `/opt/<name>`) |
| `app_port`       | `APP_PORT`    | `8080`               |
| `app_message`    | `APP_MESSAGE` | `Hello from Ansible` |
| `app_color`      | `APP_COLOR`   | `green`              |

The Nginx routes are defined by `nginx_apps` in [roles/nginx/defaults/main.yml](roles/nginx/defaults/main.yml).

## Prerequisites

- A Linux shell. On Windows, use **WSL** and do everything inside it, including creating the SSH key.
- Ansible, installed with [pipx](https://pipx.pypa.io/) so it gets its own isolated environment:
  ```bash
  sudo apt install pipx            # or: python3 -m pip install --user pipx
  pipx ensurepath                  # adds ~/.local/bin to your PATH; restart your shell after
  pipx install --include-deps ansible
  ansible --version                # check the install
  ```
  `--include-deps` is required: the `ansible`, `ansible-playbook`… commands come from the `ansible-core`
  dependency, and pipx only exposes them with this flag.
- A Google Cloud project with Compute Engine enabled.

## 1. Create a firewall rule for the lab VMs

GCP blocks most incoming traffic by default. This rule only applies to VMs that carry the network tag
`http-server`, so your other VMs in the project stay closed.

1. Go to **VPC network → Firewall** and click **Create firewall rule**:
   - Name: `tp-ansible`
   - Network: `default`, priority `1000`
   - Direction: `Ingress`, action: `Allow`
   - Targets: `Specified target tags`
   - Target tags: `http-server`
   - Source IPv4 ranges: `0.0.0.0/0`
   - Protocols and ports: TCP `80, 8080, 8081`
2. Click **Create** and check that the rule appears in the list.

> This rule opens those ports to the whole internet. That's fine for a lab, but delete the rule (and the VMs) when you're done.

## 2. Create two VMs on GCP

1. In the GCP console, open **Compute Engine → VM instances**.
2. Click **Create instance**:
   - Name: anything you like (for example `vm1`)
   - Region: `europe-west3`
   - Series: `E2`, machine type: `e2-micro`
   - Boot disk: **Debian 13 (trixie)**
   - Provisioning model: `Standard`
   - **Networking → Firewall**: check **Allow HTTP traffic**. GCP then adds the network tag `http-server`
     to the VM, which is what makes the `tp-ansible` rule apply to it.
3. Click **Create**, then repeat for the second VM.

> The app needs **Go ≥ 1.22** (see `app/go.mod`), and the role installs Go with the `golang-go` apt package.
> Debian 13 ships a recent enough version; Debian 12 does not, and the build step would fail there.

> Forgot the checkbox? Open the VM, click **Edit**, check **Allow HTTP traffic** (or add `http-server` under
> **Network tags**) and **Save**. You can check the tag in the VM details under **Networking → Network tags**.

## 3. Add your SSH key to the VMs

Ansible connects to the VMs over SSH. Each VM must know your public key.

1. Create a key if you don't have one yet. Leave the passphrase empty to keep the setup simple:
   ```bash
   ssh-keygen -t ed25519 -f ~/.ssh/id_ed25519_ansible -C ansible-gcp
   ```
   The `-C` comment matters. **GCP creates a user on the VM named after the comment at the end of the public key**
   (`ssh-ed25519 AAAA... USERNAME`). That name must match `ansible_user` in the inventory.
2. Copy the content of `~/.ssh/id_ed25519_ansible.pub`.
3. In **Compute Engine → VM instances**, click the three dots next to a VM, then **Edit**.
4. Under **Security and access → SSH Keys**, click **Add item**, paste the key and **Save**.
5. Repeat for the other VM.
6. Test the connection:
   ```bash
   ssh ansible-gcp@<VM_IP> -i ~/.ssh/id_ed25519_ansible
   ```

## 4. Configure the inventory

Edit [inventories/inventory.ini](inventories/inventory.ini) with your VMs' external IPs, your SSH user and your key:

```ini
vm1 ansible_host=<VM1_EXTERNAL_IP>
vm2 ansible_host=<VM2_EXTERNAL_IP>

[app_server]
vm1
vm2

[http_server]
vm1

[all:vars]
ansible_user=ansible-gcp
ansible_ssh_private_key_file=~/.ssh/id_ed25519_ansible
```

Check that Ansible can reach both VMs:

```bash
ansible all -m ping
```

## 5. Deploy

Run every command from the repository root so that `ansible.cfg` is picked up.

```bash
# Everything: both apps on both VMs + Nginx load balancer on vm1
ansible-playbook playbooks/site.yml

# Or step by step
ansible-playbook playbooks/app_role.yml
ansible-playbook playbooks/nginx_role.yml
```

## 6. Test

| URL                              | What you should see                                  |
|----------------------------------|------------------------------------------------------|
| `http://<VM1_IP>/`               | green page; the hostname alternates between vm1 and vm2 |
| `http://<VM1_IP>/app2/`          | orange page; the hostname alternates as well         |
| `http://<VM_IP>:8080/`           | `app` directly on one VM                             |
| `http://<VM_IP>:8081/`           | `app2` directly on one VM                            |
| `http://<VM_IP>:8080/health`     | `ok`                                                 |

## Cleaning up

Delete the two VMs and the `tp-ansible` firewall rule from the GCP console to stop paying for them.
