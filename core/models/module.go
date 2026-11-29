// Package models lists the models and effort levels a profile can launch
// with, for the picker in the chat bar.
package models

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"moa/core/config"
	"moa/core/providers"
	"moa/core/providers/registry"
	"moa/daemon/rpc"
	"moa/proto"
)

// perModelEfforts is a ModelLister whose models each list their own efforts
// (ModelOption.Efforts) instead of sharing Efforts().
type perModelEfforts interface {
	PerModelEfforts() bool
}

type Module struct {
	cfg *config.Service
	reg *registry.Registry
}

func New(cfg *config.Service, reg *registry.Registry) *Module {
	return &Module{cfg: cfg, reg: reg}
}

func (m *Module) Name() string { return "models" }

func (m *Module) Register(r *rpc.Router) {
	r.Handle("models.list", func(ctx context.Context, c *rpc.Conn, data json.RawMessage) (any, error) {
		req, err := rpc.Decode[proto.ModelsList](data)
		if err != nil {
			return nil, err
		}
		return m.List(ctx, req.ProfileID)
	})
}

func (m *Module) List(ctx context.Context, profileID string) (proto.ModelsReply, error) {
	profile, ok := m.cfg.Current().Profile(profileID)
	if !ok {
		return proto.ModelsReply{}, fmt.Errorf("profile not found")
	}
	prov, ok := m.reg.Get(profile.Provider)
	if !ok {
		return proto.ModelsReply{}, fmt.Errorf("unknown provider")
	}
	ml, ok := prov.(providers.ModelLister)
	if !ok {
		return proto.ModelsReply{ProfileID: profileID, Models: []proto.ModelOption{}, Efforts: []string{}}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 70*time.Second)
	defer cancel()
	list, err := ml.ListModels(ctx)
	if err != nil {
		return proto.ModelsReply{}, err
	}
	efforts := ml.Efforts()
	if efforts == nil {
		efforts = []string{}
	}
	reply := proto.ModelsReply{ProfileID: profileID, Models: list, Efforts: efforts}
	if ms, ok := prov.(providers.ModelSticky); ok {
		reply.ResumeKeepsModel = ms.ResumeKeepsModel()
	}
	if _, ok := prov.(providers.ModelSwitcher); ok {
		reply.SwitchesInPlace = true
	}
	if pm, ok := prov.(perModelEfforts); ok {
		reply.PerModelEfforts = pm.PerModelEfforts()
	}
	return reply, nil
}
