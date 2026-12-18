package motd

// #MOTD is a host module writing /etc/motd.
#MOTD: {
	module: "sample.motd"
	banner: *"Managed by hl" | string
}
