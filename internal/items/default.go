package items

import "aurevoir/internal/utils"

func DefaultOrder() []ItemId {
	return []ItemId{
		lockId,
		shutdownId,
		rebootId,
		logoutId,
		suspendId,
		hibernateId,
	}
}

func DefaultLabels() map[ItemId]string {
	return map[ItemId]string{
		lockId:      "Lock",
		shutdownId:  "Shutdown",
		rebootId:    "Reboot",
		logoutId:    "Logout",
		suspendId:   "Suspend",
		hibernateId: "Hibernate",
	}
}

func DefaultCmds() map[ItemId]string {
	return map[ItemId]string{
		lockId:      "loginctl lock-session",
		shutdownId:  "shutdown -h now",
		rebootId:    "shutdown -r now",
		logoutId:    "loginctl terminate-session $XDG_SESSION_ID",
		suspendId:   "systemctl suspend",
		hibernateId: "systemctl hibernate",
	}
}

func DefaultCfg() Cfg {
	defaultLabels := DefaultLabels()
	defaultCmds := DefaultCmds()

	return Cfg{
		Order: buildDefaultOrder(),
		Lock: LockCfg{
			Show:  true,
			Icon:  "",
			Label: defaultLabels[lockId],
			Cmd:   defaultCmds[lockId],
		},
		Shutdown: ShutdownCfg{
			Show:  true,
			Icon:  "",
			Label: defaultLabels[shutdownId],
			Cmd:   defaultCmds[shutdownId],
		},
		Reboot: RebootCfg{
			Show:  true,
			Icon:  "",
			Label: defaultLabels[rebootId],
			Cmd:   defaultCmds[rebootId],
		},
		Logout: LogoutCfg{
			Show:  true,
			Icon:  "",
			Label: defaultLabels[logoutId],
			Cmd:   defaultCmds[logoutId],
		},
		Suspend: SuspendCfg{
			Show:  true,
			Icon:  "",
			Label: defaultLabels[suspendId],
			Cmd:   defaultCmds[suspendId],
		},
		Hibernate: HibernateCfg{
			Show:  true,
			Icon:  "",
			Label: defaultLabels[hibernateId],
			Cmd:   defaultCmds[hibernateId],
		},
	}
}

func buildDefaultOrder() OrderCfg {
	itemIds := DefaultOrder()

	itemIdsStr := make([]string, len(itemIds))
	for i, v := range itemIds {
		itemIdsStr[i] = string(v)
	}

	expectedItemIdsStr := utils.SliceToSet(itemIdsStr)

	expectedItemIds := make(map[ItemId]struct{}, len(expectedItemIdsStr))
	for k := range expectedItemIdsStr {
		expectedItemIds[ItemId(k)] = struct{}{}
	}

	return OrderCfg{
		expectedItemIds: expectedItemIds,
		ItemIds:         itemIds,
	}
}
