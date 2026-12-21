package openai

// External callers can construct the released v4 Agent positionally.
var _ = func(a Agent) Agent {
	return Agent{
		a.ID, a.CreatedAt, a.Instructions, a.Metadata, a.Model, a.MultiAgent, a.Name, a.Object,
		a.Reasoning, a.ServiceTier, a.Text, a.Tools, a.UpdatedAt, a.Compaction, a.Experimental, a.JSON,
	}
}
