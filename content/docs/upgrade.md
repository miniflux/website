---
title: Upgrading Miniflux
url: /docs/upgrade.html
---
<div class="warning">
Please do not update the software blindly without reading the release notes.
Always check for breaking changes.
</div>

<h2 id="instructions">Instructions <a class="anchor" href="#instructions" title="Permalink">¶</a></h2>

1. Export the environment variable `DATABASE_URL` if not already done.
2. Disconnect all users by flushing all sessions: `miniflux -flush-sessions`.
3. Stop the process.
4. [Backup your database]({{< ref "database.md" >}}#backup).
5. Verify that your backup is working.
6. Upgrade the `miniflux` binary itself.
7. Run database migrations: `miniflux -migrate` or set the environment variable `RUN_MIGRATIONS=1`.
8. Start the process again.

Migrations do not run automatically by default because only one process should change the database schema at a time.
If you run several Miniflux instances, for example with a container orchestrator, run the migrations from a single one.

<h2 id="deb">Debian Systems <a class="anchor" href="#deb" title="Permalink">¶</a></h2>

Follow the instructions mentioned above and run: `dpkg -i miniflux_2.x.x_amd64.deb`.
If you are using the APT repository, run `apt upgrade miniflux`.

**Do not forget to run the database migrations.** The simplest way is to add `RUN_MIGRATIONS=1` in your `miniflux.conf`.

<h2 id="rpm">RPM Systems <a class="anchor" href="#rpm" title="Permalink">¶</a></h2>

Follow the instructions mentioned above and run: `rpm -Uvh miniflux-2.x.x-1.0.x86_64.rpm`.

**Do not forget to run the database migrations as mentioned above.**

<h2 id="docker">Docker Containers <a class="anchor" href="#docker" title="Permalink">¶</a></h2>

- Pull the new image with the new tag: `docker pull miniflux/miniflux:2.x.x`.
- Stop and remove the old container: `docker stop <container_name> && docker rm <container_name>`.
- Start a new container with the latest tag: `docker run -d -p 80:8080 miniflux/miniflux:2.x.x`.

If you use Docker Compose, define the new tag in the YAML file and restart the container.

**Do not forget to run the database migrations.** Set the environment variable `RUN_MIGRATIONS=1`.
