# TP ANGULAR LOGIN 2026-2027

## Install Ansible

First things first: you need to install Ansible on your machine!

### Windows

There is no native version of Ansible for Windows, so you need WSL on your machine (it should already be installed, as Docker also requires it).

In WSL, follow the Linux instructions.

### Linux

The easiest way to install Ansible is to use pipx. It is a package manager that installs Python applications in isolated environments, to avoid dependency conflicts.

1. Install pipx:

   ```bash
   sudo apt update
   sudo apt install pipx
   ```

2. Install Ansible with pipx:

   ```bash
   pipx install --include-deps ansible
   ```

3. Add the directory that contains the pipx applications to your `PATH`. The easiest way is to let pipx do it:

   ```bash
   pipx ensurepath
   ```

4. To apply this change, open a new terminal or run:

   ```bash
   source ~/.bashrc
   ```

### macOS

The easiest way to install Ansible is to use the Homebrew package manager.

Install Homebrew with the following command:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
```

Then install Ansible with Homebrew:

```bash
brew install ansible
```

## Create and configure Virtual Machine on GCP for Ansible

### Create two Virtual Machines (VMs)

1. Open the GCP console, search for **Compute Engine**, then click **VM instances**.
2. Click **Create instance** and fill in the form:
    - **Name**: any name you like
    - **Region**: `europe-west3`
    - **Series**: **E2**
    - **Machine type**: `e2-micro`
    - **Provisioning model**: leave it on **Standard**
3. Click **Create**.
4. Repeat steps 2 and 3 to create a second VM.

### Configure your SSH key

Ansible connects to your VMs over SSH, so each VM must know your public SSH key.

5. Check that you have an SSH key in your `$HOME/.ssh` folder (same location on Windows, but you need to create it in WSL!).
   If you don't have one, generate it with `ssh-keygen`. It creates two files: a private key (`id_rsa` or `id_ed25519`) and a public key (`id_rsa.pub` or `id_ed25519.pub`). The names may vary if you already have other keys.
6. Copy the content of the `.pub` file.
7. In **Compute Engine → VM instances**, click the three dots next to a VM, then **Edit**.
8. Scroll down to **Security and access → SSH Keys** and click **Add item**.
9. Paste your public key and click **Save**.
10. Repeat steps 7 to 9 for every VM.

Your username on the VMs is the same as on your machine.

11. Test the connection to each VM:

    ```bash
    ssh USERNAME@VM_IP
    ```

### Configure the firewall

By default, Google Cloud blocks all incoming traffic to your VMs, except for a few ports opened by default rules. You need to create your own firewall rule.

12. In the GCP console, open the menu and go to **VPC network → Firewall** (or type "Firewall" in the search bar).
13. Click **Create firewall rule** and fill in the form:
    - **Name**: `tp-ansible`
    - **Logs**: Off
    - **Network**: `default`
    - **Priority**: `1000`
    - **Direction of traffic**: Ingress
    - **Action on match**: Allow
    - **Targets**: All instances in the network
    - **Source IPv4 ranges**: `0.0.0.0/0`
    - **Protocols and ports**: Specified protocols and ports → TCP: `80, 8080, 8081`
14. Click **Create**.
15. Check that your rule appears in the list.

You are now ready to start the TP!


## Ansible
### I. Inventory

To run tasks on your machines, Ansible needs to know where they are. This is the role of the **inventory**.

The simplest inventory is just a list of IP addresses:

```ini
XXX.XXX.XXX.XXX
YYY.YYY.YYY.YYY
```

If you don't give more information, Ansible connects with the username of your local machine. This works here, because the SSH key you added to the VMs comes from this machine.

1. Create a file named `inventory.ini` and add the IPs of your VMs.
2. Check that Ansible can connect to your machines:

   ```bash
   ansible -i inventory.ini all -m ping
   ```

    - `-i inventory.ini`: the path to your inventory
    - `all`: run on every machine of the inventory
    - `-m ping`: run the [ping module](https://docs.ansible.com/ansible/latest/collections/ansible/builtin/ping_module.html) on them. This module checks that Ansible can connect over SSH and run Python on the machine.

   You should see something like this:

   ```
   34.159.178.185 | SUCCESS => {
       "ansible_facts": {
           "discovered_interpreter_python": "/usr/bin/python3"
       },
       "changed": false,
       "ping": "pong"
   }
   34.141.24.129 | SUCCESS => {
       "ansible_facts": {
           "discovered_interpreter_python": "/usr/bin/python3"
       },
       "changed": false,
       "ping": "pong"
   }
   ```

An inventory may contain a lot of different machines. And you may not want to always execute your command on all of them. To fix this issue, you can create **groups** of machines

3. Create two groups, one per machine, named `Group1` and `Group2`. To create a group, add `[GROUP_NAME]` above the IPs that belong to it.
4. Run the previous command again, replacing `all` with the name of one of your groups. Only the machines of this group should answer.

This is only the basics of inventories. To learn more, read the [inventory guide](https://docs.ansible.com/ansible/latest/inventory_guide/intro_inventory.html).

### II. Your first playbook

You now know how to write an inventory and how to run a module from the command line. Let's do more complex actions. For that, you need two Ansible concepts: **tasks** and **playbooks**.

#### Tasks

A **task** is the smallest unit of work in Ansible. It performs one precise action: install a package, edit a file, create a folder…

Here is a task that creates a file:

```yaml
- name: Create a file in tmp folder
  ansible.builtin.command:
    cmd: touch /tmp/my_file.txt
```

It has three parts:

- `name: Create a file in tmp folder`: the name of the task. It is displayed when the task runs.
- `ansible.builtin.command`: the **module** used by the task. The [command module](https://docs.ansible.com/ansible/latest/collections/ansible/builtin/command_module.html) simply runs a command on the machine.
- `cmd`: an **argument** of the module. Here, the command to run on the machine.

Every module has its own documentation page, with the list of its arguments. Tip: searching "ansible MODULE_NAME" on Google is often faster than the search engine of the documentation.

#### Playbooks

A **playbook** is a YAML file that contains a list of **plays**. A play links a group of machines to the tasks (or roles) to run on them.

Here is a playbook with a single play:

```yaml
- name: Create a directory
  hosts: all
  tasks:
    - name: Create a folder in tmp folder
      ansible.builtin.command:
        cmd: mkdir /tmp/test
```

This play has:

- a `name`
- `hosts`: the machines or groups of your inventory concerned by this play (`all` means every machine)
- `tasks`: the list of tasks to run on these machines

#### Run a playbook

To run a playbook, use the `ansible-playbook` command:

```bash
ansible-playbook -i INVENTORY_FILE -l NAME_OF_GROUP PATH_TO_PLAYBOOK
```

- `-i`: the path to your inventory
- `-l`: limit the run to a group (or a machine) of your inventory

1. Create a file named `playbook_mkdir.yml` and copy the example playbook into it. Run the playbook and check that the folder `/tmp/test` exists on your VMs.
2. Run the playbook a second time. **What happens? Why?**
3. Fix the problem by using another module. Run the playbook several times to check that it works.

<details>
<summary>Hint</summary>

Look at the [list of builtin modules](https://docs.ansible.com/ansible/latest/collections/index_module.html#ansible-builtin) and find a module that can create a folder.

</details>

#### A key principle of Ansible: idempotence

You just discovered **idempotence**. An operation is idempotent if running it once or several times gives exactly the same result.

With Ansible, you don't describe **how** to do an action, but the **state** you want for your system. With the `command` module, you tell Ansible exactly which command to run, and it doesn't check whether the command was already executed. This is why you should prefer dedicated modules: they do nothing if the system is already in the expected state. Use the `command` module only when no module exists for what you want to do.

### III. Deploy a tiny Go HTTP server

In the rest of this lab, you will deploy a small HTTP server written in Go on your two machines. Then, you will add an nginx server on one of them to balance the load. Everything will be automated, configurable and repeatable!

#### Organize your project

1. Update your inventory to have two groups of machines: `app_server` and `http_server`. Name your machines `vm1` and `vm2`, using this syntax in the inventory: `MACHINE_NAME ansible_host=MACHINE_IP`.
    - `app_server` contains both machines.
    - `http_server` contains only `vm1`. It will be the entry point of your infrastructure.

Now, let's organize the repository:

- `inventories/`: your inventories. In real projects, you often have several inventories, for example one per environment (production, staging, test…).
- `playbooks/`: your playbooks.
- `roles/`: your roles (more on this later).

2. Create these three folders in your project and move your inventory into the right one.

You can configure Ansible with a file named `ansible.cfg` at the root of your project.

3. Create this file with the following content:

   ```ini
   [defaults]
   inventory = inventories/inventory.ini
   ```

   This tells Ansible that `inventories/inventory.ini` is your default inventory, so you don't need the `-i` option anymore.

#### Deploy the Go application

To deploy the Go application on your VMs, you need to:

- install the Go compiler on the machines
- copy the application and compile it
- create a systemd service to run the application (and restart it if the VM reboots)
- start this service

4. Create a new playbook `playbooks/app.yml`, with a play that runs only on the group `app_server`.
5. Add a task that installs the Go compiler (apt package `golang-go`) with the [apt module](https://docs.ansible.com/ansible/latest/collections/ansible/builtin/apt_module.html). Set `update_cache` to `true`.
   Installing a package requires root privileges: add `become: true` to your play to run the tasks as root.
6. Add a task that copies the application source code to `/opt/app/src/` on the VMs, with the [copy module](https://docs.ansible.com/ansible/latest/collections/ansible/builtin/copy_module.html). The source code is in the `app/` folder at the root of the project. **Caution: the files must be copied from your host machine to the VMs!**

   <details>
   <summary>Hint</summary>

   A relative `src` path is resolved from the folder of the playbook, so the `app/` folder is at `../app/`.

   </details>
7. Now you need to compile the application. There is no Go module in Ansible core, so for once, you will use the `command` module. Add a task that runs `go build -o /opt/app/app` in the `/opt/app/src/` directory.

Your application is compiled. Now you need a service to run it.

#### Create a systemd service with a template

When you configure a machine, you often need to generate configuration files with a specific structure. This is the case here: to declare the service of your Go application, systemd needs a file `/etc/systemd/system/app.service`. This file defines the path to the executable, a restart policy and some environment variables.

The Go application reads three environment variables:

- `APP_PORT`: the port of the HTTP server
- `APP_MESSAGE`: the message displayed on the page
- `APP_COLOR`: the background color

In Ansible, you can define **variables**, for example at the play level:

```yaml
- name: Example of play with variables
  vars:
    app_port: 8080
    app_message: "Hello from Ansible"
    app_color: "lightblue"
  tasks:
    ...
```

You will create one Ansible variable for each environment variable of the application. Then, to build a configuration file from these variables, you will use a **template**.

8. Add these three variables to your play.
9. On your host machine, create the file `playbooks/templates/app.service.j2` with the following content. The `template` module automatically looks for templates in the `templates/` folder next to the playbook.

   ```ini
   [Unit]
   Description=Lab web application
   After=network.target

   [Service]
   ExecStart=/opt/app/app
   Environment="APP_PORT={{ app_port }}"
   Environment="APP_MESSAGE={{ app_message }}"
   Environment="APP_COLOR={{ app_color }}"
   Restart=always

   [Install]
   WantedBy=multi-user.target
   ```

   The values between double curly brackets, like `{{ app_port }}`, use the **Jinja2** syntax: Ansible replaces `{{ app_port }}` with the value of the variable `app_port`.

10. Add a task that renders this template to `/etc/systemd/system/app.service`, with the [template module](https://docs.ansible.com/ansible/latest/collections/ansible/builtin/template_module.html). Read the documentation to understand how it works.
11. Add a last task that starts the service and enables it at boot, with the [systemd_service module](https://docs.ansible.com/ansible/latest/collections/ansible/builtin/systemd_service_module.html). Look at its `state` argument.
    For systemd, the name of a service is the file name without `.service`: the service defined in `app.service` is named `app`.
12. Run the playbook, then open `http://IP_OF_VM:PORT/` in your browser.
13. Change the value of `app_message` and run the playbook again. **What happens? Is the message the same?** Don't worry, this is expected.

#### Handlers

In step 11, you used `state: started`. When you run the playbook again, the module checks whether the service is started. If it is, it does nothing! But the service file changed, so the service must be restarted to use the new values.

To do that, you will use a **handler**: when the template changes, it notifies a handler that restarts the service.

A **handler** is a task like the others, with two differences:

- it is written in a `handlers:` section of the play, at the same level as `tasks:`
- it runs only when another task **notifies** it with `notify:`, and only if that task reported `changed`

Handlers run **at the end of the play**, after all the tasks. If a handler is notified several times during the play, it runs only once.

```yaml
- name: Example of play with a handler
  hosts: app_server
  tasks:
    - name: Render the service file
      ansible.builtin.template:
        ...
      notify: Restart app          # must match the name of the handler exactly

  handlers:
    - name: Restart app
      ansible.builtin.systemd_service:
        ...
```

Documentation: [Handlers](https://docs.ansible.com/ansible/latest/playbook_guide/playbooks_handlers.html)

14. Add a `handlers:` section to your play, with a handler named `Restart app` that restarts the `app` service. Use the `ansible.builtin.systemd_service` module with `state: restarted`, and add `daemon_reload: true`: when a service file changes, systemd must read it again before restarting the service.
15. Add `notify: Restart app` to your template task.
16. Change the value of `app_message` and run the playbook. At the end of the output, you should see:

    ```
    RUNNING HANDLER [Restart app] ****************************************
    changed: [vm1]
    changed: [vm2]
    ```

    Refresh your browser: the message has changed!

17. Run the playbook again without changing anything. **Does the handler run? Why?**
18. In `app/main.go`, change the text `Served by` into `Powered by`. Run the playbook and refresh your browser. **Is the new text displayed? Which task should also notify the handler so that the new version of the code is deployed?**

> Handlers run after all the tasks: when the handler restarts the service, the application has already been rebuilt with the new code.

Well done! You can now deploy the Go application on all the machines of a group.

Now, what if you want to deploy the application a second time, on port 8081? Copy and paste the playbook? Never!

### IV. Reuse your code with roles

You now want to deploy a **second instance** of the application on the same VMs, named `app2`, running on port `8081`, with its own message and color.

Copy-pasting is never a good idea. Ansible has a solution for this: **roles**. A role is a reusable package that contains everything needed to configure one thing: tasks, handlers, templates, files and default variables. You can see it as a function: you write it once, then you call it as many times as you want, with different parameters.

A role has the following structure:

- `tasks/main.yml`: the tasks of the role
- `handlers/main.yml`: the handlers of the role
- `templates/`: the templates used by the role
- `files/`: the static files used by the role
- `defaults/main.yml`: the default values of the role variables

When a role uses the `template` module, Ansible automatically looks for the file in the `templates/` folder of the role. Same thing for the `copy` module and the `files/` folder.

#### Create the role

1. By default, Ansible looks for roles next to the playbook (in `playbooks/roles/`). Yours will be in the `roles/` folder at the root of the project: add the line `roles_path = roles` to the `[defaults]` section of your `ansible.cfg`.
2. Create the file structure of the role `app`.

   <details>
   <summary>Hint</summary>

   The command `ansible-galaxy role init roles/app` creates the whole structure for you. You can delete the folders you don't need.

   </details>

3. Move the content of your playbook into the role:
    - the tasks to `roles/app/tasks/main.yml` (only the list of tasks, without the play around them)
    - the handler to `roles/app/handlers/main.yml`
    - the template from `playbooks/templates/` to `roles/app/templates/app.service.j2`
    - the variables to `roles/app/defaults/main.yml`
    - the application code from `app/` to `roles/app/files/app`
4. The application source code has moved: update its path in the copy task of the role.

   <details>
   <summary>Hint</summary>

   In a role, a relative `src` path is resolved from the `files/` folder of the role. `../app/` doesn't work anymore: just use `app/`.

   </details>

5. Your `app.yml` playbook is now very short. Replace its tasks with a `roles` section that calls the role `app`:

   ```yaml
     roles:
       - app
   ```

6. Run the playbook. You only moved some code, so nothing should change on the VMs: the template, copy and service tasks should be `ok`.

#### Make the role reusable

For now, the role can only deploy one application: the directory `/opt/app`, the service file `app.service` and the service name `app` are hardcoded. If you called the role a second time, the second instance would overwrite the first one!

7. Add a variable `app_name` to `roles/app/defaults/main.yml`, with the default value `app`. Then use it everywhere the name of the application is written in the role (tasks, handler and template): `/opt/{{ app_name }}/src`, `/etc/systemd/system/{{ app_name }}.service`…
8. Run the playbook. The default value is `app`, so the generated paths are the same as before, and nothing should change on the VMs. This is a good way to check that you didn't break anything!
9. Add a second play at the end of `playbooks/app.yml` to deploy the `app2` instance. You can give values to the variables of a role when you call it:

   ```yaml
   - name: Deploy the second application
     hosts: app_server
     become: true
     roles:
       - role: app
         vars:
           app_name: app2
           app_port: 8081
           app_message: "Hello from the second instance"
           app_color: "orange"
   ```

10. Run the playbook, then open `http://IP_OF_VM:8081/`. Your two applications are running side by side on each VM!

### V. Load balance with nginx

Your application runs on two VMs, but your users shouldn't have to choose which VM to call. You will put a **load balancer** in front of them: it receives the requests and distributes them between several servers. If one server goes down, the others still answer.

You will use **nginx** on vm1 (the `http_server` group) as the entry point of your application:

#### Install nginx

1. Create a role `nginx`, and a playbook `playbooks/nginx.yml` that applies it to the `http_server` group.
2. In the role, add a task that installs the apt package `nginx`, and a task that makes sure the `nginx` service is started and enabled at boot. Run the playbook and open `http://IP_OF_VM1/`: you should see the nginx welcome page.
3. This welcome page is a default website, enabled by the file `/etc/nginx/sites-enabled/default`. You don't need it: **add a task that deletes this file** (you already know the module that manages files!).

#### Configure the load balancer

To load balance your application, the nginx configuration looks like this:

```nginx
upstream app {
    server IP_OF_VM1:8080;
    server IP_OF_VM2:8080;
}

server {
    listen 80;

    location / {
        proxy_pass http://app;
    }
}
```

- `upstream` declares a group of servers named `app`. By default, nginx sends the requests to them one after the other.
- `server` declares a website listening on port 80. `location /` matches every URL, and `proxy_pass` forwards the requests to the upstream `app`.

You could write the IPs by hand… but they are already in your inventory! And each time you add a VM, you would have to update this file. Jinja2 templates can do more than replace variables: they can also **loop**.

4. Create the template `roles/nginx/templates/loadbalancer.conf.j2`:

   ```nginx
   upstream app {
   {% for host in groups['app_server'] %}
       server {{ hostvars[host]['ansible_host'] }}:8080;
   {% endfor %}
   }

   server {
       listen 80;

       location / {
           proxy_pass http://app;
       }
   }
   ```

    - `{% for ... %}` … `{% endfor %}` is a Jinja2 loop: the lines inside are repeated for each element of the list.
    - `groups['app_server']` is the list of the machines of the group `app_server` in your inventory.
    - `hostvars[host]` gives access to the variables of a machine. `ansible_host` is the IP you wrote in the inventory.

5. Add a task that renders this template to `/etc/nginx/conf.d/loadbalancer.conf`. **Put this task before the task that starts nginx**: you configure a service first, then you start it. Otherwise, if one day you deploy a broken configuration, nginx will fail to start, and the playbook will stop before it reaches the task that could fix it!
6. Like systemd, nginx doesn't read its configuration again by itself. Add a handler `Reload nginx` (`state: reloaded`), and notify it from the template task and from the task that deletes the default website.
7. Run the playbook, then look at the generated file:

   ```bash
   ansible http_server -m ansible.builtin.command -a "cat /etc/nginx/conf.d/loadbalancer.conf"
   ```

8. Open `http://IP_OF_VM1/` and refresh the page several times. Look at the name of the machine displayed on the page: what do you see?

#### Add the second application

Your `app2` application should also be reachable through the load balancer, at `http://IP_OF_VM1/app2/`.

9. In your template, add a second `upstream` named `app2` (on port 8081), and a second `location` in the `server` block:

   ```nginx
       location /app2/ {
           proxy_pass http://app2/;
       }
   ```

   > The `/` at the end of `http://app2/` matters: it tells nginx to remove `/app2/` from the URL before forwarding the request to the application.

   Run the playbook and check that `http://IP_OF_VM1/app2/` works.

10. Your template now contains two almost identical `upstream` blocks, with hardcoded ports. Let's use a variable instead! Define the list of the applications in `roles/nginx/defaults/main.yml`:

    ```yaml
    nginx_apps:
      - name: app
        port: 8080
        path: /
      - name: app2
        port: 8081
        path: /app2/
    ```

    Rewrite your template with loops on `nginx_apps`, to generate one `upstream` and one `location` for each application. Inside a loop, you can access the fields of an element with a dot: `{{ app.port }}`.

    <details>
    <summary>Hint</summary>

    For the `upstream` blocks, you need a loop inside another loop: one on the applications, and one on the machines. And don't forget the `{{ }}` around your variables: without them, Jinja2 writes the text as it is.

    </details>

    Run the playbook: both URLs should still work. If one day you add an application, you just have to add it to the list!

#### Deploy everything at once

11. You now have two playbooks. Create a playbook `playbooks/site.yml` that runs both of them, with `ansible.builtin.import_playbook`:

    ```yaml
    - name: Deploy the applications
      ansible.builtin.import_playbook: app.yml

    - name: Deploy the load balancer
      ansible.builtin.import_playbook: nginx.yml
    ```

    Run it: with a single command, you deploy your whole infrastructure!

### VI. Going further

#### Add a third VM

To see the power of Ansible, scale your infrastructure:

1. Create a third VM on GCP (don't forget your SSH key!).
2. Update your inventory:
    - add the new VM to the `app_server` group
    - remove vm1 (the machine of the `http_server` group) from the `app_server` group: it will only be the load balancer
3. Reset your VMs on GCP, then run `site.yml` again.

#### Don't repeat yourself

The list of your applications is declared twice: once in the `app.yml` playbook, and once in the `nginx` role. Change your code so that each application is declared only once!

<details>
<summary>Hint 1</summary>

Variables can also be defined in the inventory, for all the machines: create the file `inventories/group_vars/all.yml`. Both playbooks can read the variables of this file.

</details>

<details>
<summary>Hint 2</summary>

To call the `app` role once per application, look at the [include_role module](https://docs.ansible.com/ansible/latest/collections/ansible/builtin/include_role_module.html): unlike the `roles:` section, it is a task, so it accepts a `loop`.

</details>
