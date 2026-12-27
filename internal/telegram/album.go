package telegram

import (
	"context"
	"slices"

	"github.com/rawizhere/pabochan/internal/store"
)

func (b *Bot) sendParts(ctx context.Context, d store.Delivery, parts []part) error {
	if len(d.SentKeys) == 0 && d.PartsSent > 0 {
		for _, sent := range parts[:min(d.PartsSent, len(parts))] {
			d.SentKeys = sent.appendKeys(d.SentKeys)
		}
	}
	pending := remaining(parts, d.SentKeys)
	for len(pending) > 0 {
		p := pending[0]
		pending = pending[1:]
		sent, err := p.send(ctx, b)
		if refused(err) && len(p.files) > 0 && !p.document {
			pending = append(p.documents(), pending...)
			continue
		}
		if err != nil {
			return err
		}
		d.SentKeys = p.appendKeys(d.SentKeys)
		gone, err := b.Store.PartSent(ctx, d, sent)
		if err != nil || gone {
			return err
		}
	}
	return nil
}

func remaining(parts []part, sentKeys []string) []part {
	done := map[string]bool{}
	for _, key := range sentKeys {
		done[key] = true
	}
	var pending []part
	for _, p := range parts {
		if done["text"] {
			p.text = nil
		}
		if done["sticker"] {
			p.sticker = ""
		}
		p.files = slices.DeleteFunc(p.files, func(f deliveryFile) bool { return done[f.key] })
		if p.text != nil || p.sticker != "" || len(p.files) > 0 {
			pending = append(pending, p)
		}
	}
	return pending
}

func (p part) appendKeys(keys []string) []string {
	if p.text != nil {
		keys = append(keys, "text")
	}
	if p.sticker != "" {
		keys = append(keys, "sticker")
	}
	for _, file := range p.files {
		keys = append(keys, file.key)
	}
	return keys
}

func (p part) documents() []part {
	var out []part
	for i, f := range p.files {
		single := part{common: p.common, files: []deliveryFile{f}, url: p.url, document: true}
		if i == 0 && p.text != nil {
			single.text = p.text
		}
		out = append(out, single)
	}
	return out
}
