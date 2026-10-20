package cli

import (
	"cashbackmerge/internal/reportjson"
	"cashbackmerge/internal/simulation"
	"cashbackmerge/internal/strategy"
	"fmt"
	"os"
)

func runSimulation(options SimulateOptions) error {
	config, err := loadConfig(options.ConfigPath)
	if err != nil {
		return err
	}

	factory, err := strategyFactory(options.Strategy)
	if err != nil {
		return err
	}

	report, err := simulation.Run(config, options.Players, options.Seed, factory)
	if err != nil {
		return fmt.Errorf("run simulation: %w", err)
	}

	outputFile, err := os.Create(options.OutputPath)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}

	encodeErr := reportjson.Encode(outputFile, report)
	closeErr := outputFile.Close()
	if encodeErr != nil {
		return fmt.Errorf("write report: %w", encodeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close report: %w", closeErr)
	}

	return nil
}

func strategyFactory(name string) (simulation.StrategyFactory, error) {
	switch name {
	case defaultStrategy:
		return simulation.StrategyFactory{
			Name: defaultStrategy,
			Create: func(seed uint64) simulation.Strategy {
				return strategy.NewRandom(seed)
			},
		}, nil
	case greedyScoreStrategy:
		return simulation.StrategyFactory{
			Name: greedyScoreStrategy,
			Create: func(uint64) simulation.Strategy {
				return strategy.NewGreedyScore()
			},
		}, nil
	default:
		return simulation.StrategyFactory{}, fmt.Errorf("unknown strategy %q", name)
	}
}
