package app

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/egoist/mygo"
)

func (a *app) updateMenuItem() *mygo.MenuItem {
	return &mygo.MenuItem{Label: a.tr("update.check"), Click: func(*mygo.MenuItem, *mygo.Window) {
		a.win.Update(func() { a.checkUpdates(true) })
	}}
}

func (a *app) autoUpdate() {
	if a.quitting {
		return
	}
	a.schedule(24*time.Hour, a.autoUpdate)
	a.checkUpdates(false)
}

func (a *app) checkUpdates(manual bool) {
	notify := func(msg string) {
		if manual {
			mygo.Dialog.Message(mygo.MessageOptions{Message: msg})
		}
	}
	if a.quitting {
		return
	}
	if a.updating {
		if manual {
			a.manualCheck = true
		}
		notify(a.tr("update.busy"))
		return
	}
	if !mygo.Updater.Enabled() {
		notify(a.tr("update.disabled"))
		return
	}
	a.updating = true
	a.manualCheck = manual
	win := a.win
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		up, err := mygo.Updater.Check(ctx)
		win.Update(func() {
			a.updating = false
			// A menu click during an automatic check should also receive its result.
			manual = a.manualCheck
			a.manualCheck = false
			s := a.data.Settings
			if a.quitting {
				return
			}
			if err != nil {
				var missing *missingManifest
				if errors.As(err, &missing) {
					notify(a.tr("update.unavailable", mygo.App.Version(), missing.tag))
					return
				}
				log.Println("update check:", err)
				notify(a.tr("update.failed"))
				return
			}
			if up == nil {
				notify(a.tr("update.latest", mygo.App.Version()))
				return
			}
			if !manual && s.SkippedVersion == up.Version {
				return
			}
			a.updating = true
			res, err := mygo.Dialog.Message(mygo.MessageOptions{
				Message: a.tr("update.offer", up.Version, mygo.App.Version()), Detail: up.Notes,
				Buttons:      []string{a.tr("update.install"), a.tr("update.later"), a.tr("update.skip")},
				CancelButton: 1, DefaultButton: 1,
			})
			if err != nil || res.Button != 0 || a.quitting {
				a.updating = false
				if err == nil && res.Button == 2 {
					s.SkippedVersion = up.Version
					a.save()
				}
				return
			}
			go a.installUpdate(win, up)
		})
	}()
}

func (a *app) installUpdate(win *mygo.Window, up *mygo.Update) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	last := -1
	err := up.Install(ctx, func(done, total int64) {
		if total <= 0 {
			return
		}
		value := float64(done) / float64(total)
		if pct := int(value * 100); pct != last {
			last = pct
			win.Update(func() { win.SetProgressBar(mygo.ProgressBar{Value: value}) })
		}
	})
	win.Update(func() {
		win.SetProgressBar(mygo.ProgressBar{})
		if a.quitting {
			return
		}
		if err != nil {
			a.updating = false
			log.Println("update install:", err)
			mygo.Dialog.Message(mygo.MessageOptions{Message: a.tr("update.error")})
			return
		}
		// Relaunch follows the normal quit path, including the store's final flush.
		mygo.App.Relaunch()
	})
}
