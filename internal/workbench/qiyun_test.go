package workbench

import (
	"testing"
	"time"

	"github.com/vivaui/viva/components"
	"motty/internal/sshconn"
)

func TestQiyunDesktopLayoutSurvivesCustomization(t *testing.T) {
	options := freshOptions(t)
	options.ClassicLayout = true
	first := newTestState(t, options)
	if first.panelEdge(sidePanelFiles) != components.DockBottom ||
		first.panelEdge(sidePanelMonitor) != components.DockLeft || !first.monitorPanelAutoOpen || !first.sftpPanelAutoOpen {
		t.Fatal("expected files below the shell and monitoring on the left in a new profile")
	}
	first.setPanelEdge(sidePanelFiles, components.DockRight)
	first.setPanelEdge(sidePanelMonitor, components.DockRight)
	first.monitorPanelAutoOpen = false
	first.sftpPanelAutoOpen = false
	first.save()
	again := newTestState(t, options)
	if again.panelEdge(sidePanelFiles) != components.DockRight ||
		again.panelEdge(sidePanelMonitor) != components.DockRight || again.monitorPanelAutoOpen || again.sftpPanelAutoOpen {
		t.Error("desktop defaults overwrote the user's saved preferences")
	}
}

func TestQiyunConnectedWorkspace(t *testing.T) {
	world, harness := newWorld(t)
	options := freshOptions(t)
	options.Dial = harness.Dial
	options.ClassicLayout = true
	options.Invalidate = func() {}
	state := newTestState(t, options)
	state.hosts, state.nextHostID = decodeHosts(sampleHosts, nil, 1)
	fake := connect(t, state, world)
	connectStatus(fake, sshconn.PhaseConnected)
	state.Wake()
	c, ok := state.deck.Context(state.deck.ActiveWorkspace())
	if !ok || !c.MonitorOpen || !c.Open {
		t.Fatalf("expected both panels after connecting, got %+v", c)
	}
}

func TestQiyunManualUpdatesDoNotScheduleFeed(t *testing.T) {
	options := freshOptions(t)
	options.ManualUpdates = true
	state := newTestState(t, options)
	defer state.stopUpdateCheck()
	state.scheduleUpdateCheck(time.Hour)
	if state.update.timer != nil || state.updateAtStart {
		t.Fatal("manual installation scheduled an upstream update")
	}
}

func TestQiyunSettingsSearchShowsOnlyAvailableLinks(t *testing.T) {
	options := freshOptions(t)
	options.ManualUpdates = true
	state := newTestState(t, options)
	about, tools := state.messages.About, state.messages.Tools
	foundIssues := false
	state.eachSettingsEntry(func(entry settingsEntry) {
		if entry.category != settingsAbout {
			return
		}
		switch entry.label {
		case about.QQ, about.Discord, about.WeChat, tools.GeneralUpdate, tools.GeneralUpdateStartup, tools.GeneralUpdateSource:
			t.Errorf("settings search points to a hidden control %q", entry.label)
		case about.Issues:
			foundIssues = true
		}
	})
	if !foundIssues {
		t.Error("missing project issue tracker")
	}
}

func TestQiyunRestorePanelPreferences(t *testing.T) {
	options := freshOptions(t)
	options.ClassicLayout = true
	state := newTestState(t, options)
	state.sftpPanelAutoOpen = false
	state.monitorPanelAutoOpen = false
	state.restoreSettingsDefaults(settingsConnection, settingsTabNone)
	if !state.monitorPanelAutoOpen || state.sftpPanelAutoOpen {
		t.Error("resetting connection preferences should only enable the monitor")
	}
	state.restoreSettingsDefaults(settingsFiles, settingsTabNone)
	if !state.sftpPanelAutoOpen {
		t.Error("resetting file preferences should enable the file panel")
	}
	again := newTestState(t, options)
	if !again.sftpPanelAutoOpen || !again.monitorPanelAutoOpen {
		t.Error("reset defaults were lost on restart")
	}
}

func TestQiyunBottomPanelFitsFileRowsAndLeavesRoomForShell(t *testing.T) {
	options := freshOptions(t)
	options.ClassicLayout = true
	state := newTestState(t, options)
	// The title, toolbar, navigation, columns and transfer controls occupy
	// about 230px. Leave space for several rows on a desktop display.
	if got := state.panelBottomHeight(sidePanelFiles, 864); got < 360 || got > 432 {
		t.Errorf("file panel does not balance rows and shell: height %v", got)
	}
	if got := state.panelBottomHeight(sidePanelFiles, 480); got > 288 {
		t.Errorf("file panel crowded out the shell in a small window: %v", got)
	}
}
