import numpy as np
import json
import math
import hiss

GENERATION_METHOD_MULTINOMIAL_DELTA = "multinomial-delta"
GENERATION_METHOD_MULTINOMIAL_DELTA_STOCHASTIC = "multinomial-delta-stochastic"
GENERATION_METHOD_MULTINOMIAL_SAMPLING = "multinomial-sampling"
DELTA_CORRECTION_TYPE_STRICT_DOUBLING = "strict-doubling"
DELTA_CORRECTION_TYPE_STRICT_QUINTUPLING = "strict-quintupling"
DELTA_CORRECTION_TYPE_LOOSE_DOUBLING = "loose-doubling"
DELTA_CORRECTION_TYPE_MID_DOUBLING = "mid-doubling"
DELTA_CORRECTION_TYPE_HIGHLANDER = "highlander"
DELTA_CORRECTION_TYPE_MAXIMAL_GENERATIONAL_DOUBLING = "maximal-generational-doubling"

DIPLOID_RECOMBINATION_STOCHASTICITY_NONE=0
DIPLOID_RECOMBINATION_STOCHASTICITY_FULL=1
DIPLOID_RECOMBINATION_STOCHASTICITY_ANCHORED=2

CACHE = {}

class Suite:
    @classmethod
    def load(cls, *names):
        experiments = []
        for name in names:
            if name not in CACHE:
                f = open(f'../results/{name}.json')
                data = json.load(f)
                f.close()
                named_experiments = []
                for experiment in data["Experiments"]:
                    named_experiments.append(Experiment(experiment))
                CACHE[name] = named_experiments
            experiments.extend(CACHE[name])
        return cls(experiments)

    def __init__(self, experiments):
        self.experiments = experiments

    def print_experiments(self):
        for exp in self.experiments:
            hiss.pln("{{blue}}%s{{/}} %d %d %s", exp.name, exp.base_fitness_level, exp.fitness_gain_per_regulatory_region, exp.fitness_method)

    def with_method(self, method):
        return Suite([e for e in self.experiments if e.generation_method == method])

    def with_method_delta_stochastic(self):
        return self.with_method(GENERATION_METHOD_MULTINOMIAL_DELTA_STOCHASTIC)
    
    def with_delta_correction_type(self, delta_correction_type):
        return Suite([e for e in self.experiments if e.delta_correction_type == delta_correction_type])
    
    def with_generations_to_apply_delta_correction(self, generations_to_apply_delta_correction):
        return Suite([e for e in self.experiments if e.generations_to_apply_delta_correction == generations_to_apply_delta_correction])
    
    def with_disallow_back_mutations(self, disallow_back_mutations):
        return Suite([e for e in self.experiments if e.disallow_back_mutations == disallow_back_mutations])

    def with_require_fixed_order(self, require_fixed_order):
        return Suite([e for e in self.experiments if e.require_fixed_order == require_fixed_order])

    def with_m(self, m):
        return Suite([e for e in self.experiments if e.num_regulatory_regions == m])
    
    def with_W(self, W):
        return Suite([e for e in self.experiments if e.binding_site_size == W])
    
    def with_base_fitness_level(self, f):
        return Suite([e for e in self.experiments if e.base_fitness_level == f])
    
    def with_fitness_gain_per_regulatory_region(self, f):
        return Suite([e for e in self.experiments if e.fitness_gain_per_regulatory_region == f])
    
    def with_fitness_method(self, f):
        return Suite([e for e in self.experiments if e.fitness_method == f])
    
    def with_fitness_pair(self, fpair):
        return Suite([e for e in self.experiments if e.base_fitness_level == fpair[0] and e.fitness_gain_per_regulatory_region == fpair[1]])
    
    def with_winning_threshold(self, w):
        return Suite([e for e in self.experiments if e.winning_threshold == w])

    def with_num_populations(self, n):
        return Suite([e for e in self.experiments if e.num_populations == n])
    
    def with_population_size(self, n):
        return Suite([e for e in self.experiments if e.population_size == n])

    def diploid_only(self):
        return Suite([e for e in self.experiments if e.diploid_population])

    def haploid_only(self):
        return Suite([e for e in self.experiments if not e.diploid_population])

    def with_diploid_expression_is_recessive(self, b):
        return Suite([e for e in self.experiments if e.diploid_expression_is_recessive == b])
    
    def with_diploid_recombination_stochasticity(self, b):
        return Suite([e for e in self.experiments if e.diploid_recombination_stochasticity == b])

    def with_diploid_recombination_rate(self, r):
        return Suite([e for e in self.experiments if e.diploid_recombination_rate == r])
    
    def with_name(self, name):
        return Suite([e for e in self.experiments if e.name == name])

    def with_lambda(self, l):
        return Suite([e for e in self.experiments if l(e)])


    @property
    def experiment(self):
        if len(self.experiments) == 0:
            raise Exception("No experiments found")
        if len(self.experiments) != 1:
            hiss.pln("{{red}}Multiple experiments found{{/}}")
            for exp in self.experiments:
                hiss.plni(1, "%s", exp.name)
            raise Exception("Suite has more than one experiment - try more filters")
        return self.experiments[0]


class Experiment:
    def __init__(self, json_data):
        self.name = json_data["Name"]

        # ExperimentDefinition
        self.seed = json_data["Seed"]
        self.num_populations = json_data["NumPopulations"]

        # PopulationParameters
        self.generation_method = json_data["GenerationMethod"]
        if "DeltaCorrectionType" in json_data:
            self.delta_correction_type = json_data["DeltaCorrectionType"]
        self.generations_to_apply_delta_correction = json_data["GenerationsToApplyDeltaCorrection"]
        self.mutation_rate = json_data["MutationRate"]
        self.population_size = json_data["PopulationSize"]
        self.num_regulatory_regions = json_data["NumRegulatoryRegions"]
        self.regulatory_region_size = json_data["RegulatoryRegionSize"]
        self.binding_site_size = json_data["BindingSiteSize"]
        self.fitness_method = json_data["FitnessMethod"]
        self.base_fitness_level = json_data["BaseFitnessLevel"]
        self.fitness_gain_per_regulatory_region = json_data["FitnessGainPerRegulatoryRegion"]
        self.multiplicative_fitness_gain = json_data["MultiplicativeFitnessGain"]
        self.necessary_coordination_fitness_gain = json_data["NecessaryCoordinationFitnessGain"]
        self.generation_time = 25
        self.max_generations = json_data["MaxGenerations"]
        self.disallow_back_mutations = json_data["DisallowBackMutations"]
        self.require_fixed_order = json_data["RequireFixedOrder"]
        if "WinningThreshold" in json_data:
            self.winning_threshold = json_data["WinningThreshold"]
        self.diploid_population = False
        if "DiploidRecombinationStochasticity" in json_data:
            self.diploid_population = json_data["DiploidPopulation"]
            self.diploid_expression = json_data["DiploidExpression"]
            self.diploid_recombination_rate = json_data["DiploidRecombinationRate"]
            self.diploid_recombination_stochasticity = json_data["DiploidRecombinationStochasticity"]
        if "Luca" in json_data:
            self.luca = json_data["Luca"]
            self.binding_site_targets = json_data["BindingSiteTargets"]
        if "RuntimePerMillionGenerations" in json_data:
            self.runtime_per_million_generations_in_seconds = np.array(json_data["RuntimePerMillionGenerations"])

        # Results
        self.num_mutations = np.array(json_data["NumCumulativeMutations"])
        self.num_disallowed_mutations = np.array(json_data["NumCumulativeDisallowedMutations"])
        self.winning_generation = np.array(json_data["WinningGeneration"])
        self.starting_distance_distribution = np.array(json_data["StartingDistanceDistribution"])

        self.generation_bins = np.logspace(np.log10(1), np.log10(self.max_generations+1), 50)
        self.generation_bin_widths = self.generation_bins[1:] - self.generation_bins[:-1]
        self.generation_bin_centers = np.sqrt(self.generation_bins[1:] * self.generation_bins[:-1])

        self.moran_generation_bins = np.concatenate([np.array([0]), np.logspace(np.log10(1), np.log10(self.max_generations+1), 50)])
        self.cumulative_moran_x = self.moran_generation_bins[1:]

        self.cumulative_generation_bins = self.moran_generation_bins
        self.cumulative_x = self.cumulative_moran_x

        self.distance_bins = np.linspace(-0.5, 100.5, 101)
        self.distance_bin_centers = (self.distance_bins[1:] + self.distance_bins[:-1])/2

        self.ease_bins = np.logspace(np.log10(0.8e-12), np.log10(1.1), 100)
        self.ease_bin_centers = np.sqrt(self.ease_bins[1:] * self.ease_bins[:-1])

    def __repr__(self):
        return self.name

    @property
    def sdd(self):
        return self.starting_distance_distribution
    
    @property
    def winning_generation_with_max(self):
        winning_generation = self.winning_generation
        winning_generation[winning_generation == -1] = self.max_generations
        return winning_generation
    
    @property
    def num_winning_generation_with_max(self):
        return np.sum(self.winning_generation_with_max == self.max_generations)
    
    @property
    def expected_waiting_time(self):
        return np.mean(self.winning_generation_with_max[self.winning_generation_with_max < self.max_generations])

    @property
    def std_waiting_time(self):
        return np.std(self.winning_generation_with_max[self.winning_generation_with_max < self.max_generations])

    @property
    def binned_winning_generation(self):
        winning_generation = self.winning_generation
        winning_generation[winning_generation == -1] = self.max_generations
        hist, _ = np.histogram(winning_generation, bins=self.generation_bins)
        return hist

    @property
    def normalized_binned_winning_generation(self):
        winning_generation = self.winning_generation
        winning_generation[winning_generation == -1] = self.max_generations
        hist, _ = np.histogram(winning_generation, bins=self.generation_bins)
        return hist / self.num_populations * 100

    @property
    def moran_winning_generation(self):
        return self.winning_generation_with_max

    @property
    def cumulative_moran_winning_generation(self):
        hist, _ = np.histogram(self.moran_winning_generation, bins=self.moran_generation_bins)
        return np.cumsum(hist) / self.num_populations
    
    @property
    def cumulative_winning_generation(self):
        hist, _ = np.histogram(self.winning_generation_with_max, bins=self.cumulative_generation_bins)
        return np.cumsum(hist) / self.num_populations

    @property
    def fraction_of_mutations_disallowed(self):
        trufa = self.num_mutations + self.num_disallowed_mutations > 0
        return self.num_disallowed_mutations[trufa] / (self.num_mutations[trufa] + self.num_disallowed_mutations[trufa])

    def binned_winning_generation_subset(self, trufa):
        winning_generation = self.winning_generation
        winning_generation[winning_generation == -1] = self.max_generations
        winning_generation = winning_generation[trufa]
        hist, _ = np.histogram(winning_generation, bins=self.generation_bins)
        return hist

    def binned_starting_distance(self, distance=1):
        starting_distance_distribution = self.starting_distance_distribution[:, :, distance].flatten()
        hist, _ = np.histogram(starting_distance_distribution, bins=self.distance_bins)
        return hist    
    
    @property
    def binned_ease_of_search(self):
        hist, _ = np.histogram(self.ease_of_search, bins=self.ease_bins)
        return hist

    @property
    def lower_quantile_runtime(self):
        return np.mean(self.runtime_per_million_generations_in_seconds[self.winning_generation > 1e5]) / 1_000_000
    

    def winning_generation_chisq(self, baseline):
        trufa = (baseline.binned_winning_generation) > 0
        return  np.sum((self.binned_winning_generation[trufa] - baseline.binned_winning_generation[trufa])*(self.binned_winning_generation[trufa] - baseline.binned_winning_generation[trufa]) / (baseline.binned_winning_generation[trufa])) / (sum(trufa) - 1)

    @property
    # TODO: I never reran this after adding d=0 to the starting distance distribution
    def ease_of_search(self):
        out = []
        rrs = self.regulatory_region_size
        numrr = self.num_regulatory_regions
        for starting_distances_for_population in self.starting_distance_distribution:
            p_region = []
            for starting_distances_for_regulatory_region in starting_distances_for_population:
                p = 0
                for i in range(len(starting_distances_for_regulatory_region)):
                    # there are starting_distances_for_regulatory_region[i] subsequences that are distance (i+1) mutations away from the target
                    p += (1-p) * starting_distances_for_regulatory_region[i] / math.pow(rrs, (i))
                p_region.append(p)
            out.append(np.min(p_region))
        return np.array(out)

    def selection_factor_for_m_matches(self, m):
        if self.fitness_method == "+":
            return (self.base_fitness_level + self.fitness_gain_per_regulatory_region*m)/self.base_fitness_level
        elif self.fitness_method == "*":
            return self.multiplicative_fitness_gain**m
        elif self.fitness_method == "NC":
            if m == self.num_regulatory_regions:
                return self.necessary_coordination_fitness_gain
            else:
                return 1.0
        
        raise Exception("Unknown fitness method")