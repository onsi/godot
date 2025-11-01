import numpy as np
import json
import hiss

class TheoryResults:
    @classmethod
    def load(cls, name):
        f = open(f'../results/{name}.json')
        data = json.load(f)
        results = []
        for result in data:
            results.append(TheoryResult(result))
        return cls(name, results)

    def __init__(self, name, results):
        self.name = name
        self.results = results

    def print_results(self):
        for r in self.results:
            hiss.pln("{{yellow}}%s{{/}}", r)
        if len(self.results) == 0:
            hiss.pln("{{yellow}}No Results{{/}}")

    def with_disallow_back_mutations(self, disallow_back_mutations):
        return TheoryResults(self.name, [r for r in self.results if r.disallow_back_mutations == disallow_back_mutations])

    def with_require_fixed_order(self, require_fixed_order):
        return TheoryResults(self.name, [r for r in self.results if r.require_fixed_order == require_fixed_order])

    def with_m(self, m):
        return TheoryResults(self.name, [r for r in self.results if r.num_regulatory_regions == m])
    
    def with_W(self, W):
        return TheoryResults(self.name, [r for r in self.results if r.binding_site_size == W])
    
    def with_fitness_parameter(self, f):
        return TheoryResults(self.name, [r for r in self.results if r.fitness_parameter == f])
    
    def with_fitness_type(self, f):
        return TheoryResults(self.name, [r for r in self.results if r.fitness_type == f])

    def with_fitness_type_mult(self):
        return self.with_fitness_type("Mult")

    def with_fitness_type_necessary_coordination(self):
        return self.with_fitness_type("Final")

    def with_distance_classes(self, d):
        return TheoryResults(self.name, [r for r in self.results if r.distance_classes == d])

    def with_section_tag(self, tag):
        return TheoryResults(self.name, [r for r in self.results if r.section_tag == tag])

    def with_section_number(self, tag):
        return TheoryResults(self.name, [r for r in self.results if r.section_number == tag])

    def with_stochastic_tunneling(self, tunneling):
        return TheoryResults(self.name, [r for r in self.results if r.with_stochastic_tunneling == tunneling])
    
    def with_hit_variables(self):
        return TheoryResults(self.name, [r for r in self.results if "n1=" in r.section_line])

    def has_result(self):
        return len(self.results) > 0

    @property
    def result(self):
        if len(self.results) == 0:
            raise Exception("No results found")
        if len(self.results) != 1:
            hiss.pln("{{red}}Multiple results found{{/}}")
            for r in self.results:
                hiss.plni(1, "%s", r)
            raise Exception("Results set has more than one result - try more filters")
        return self.results[0]

class TheoryResult:
    def __init__(self, json_data):
        self.section_tag = json_data["SectionTag"]
        self.section_number = json_data["SectionNumber"]
        self.section_line = json_data["SectionLine"]
        self.function_line = json_data["FunctionLine"]
        self.population_size = json_data["PopulationSize"]
        self.num_regulatory_regions = json_data["NumRegulatoryRegions"]
        self.regulatory_region_size = json_data["RegulatoryRegionSize"]
        self.binding_site_size = json_data["BindingSiteSize"]
        self.mutation_rate = json_data["MutationRate"]
        self.distance_classes = json_data["DistanceClasses"]
        self.fitness_type = json_data["FitnessType"]
        self.fitness_parameter = json_data["FitnessParameter"]
        self.with_stochastic_tunneling = json_data["WithStochasticTunneling"]
        self.disallow_back_mutations = json_data["DisallowBackMutations"]
        self.require_fixed_order = json_data["RequireFixedOrder"]
        self.expected_waiting_time = json_data["ExpectedWaitingTime"]
        self.quartiles = np.array(json_data["Quartiles"],dtype=float)
        if self.expected_waiting_time == -1:
            self.expected_waiting_time = np.nan
        self.quartiles[self.quartiles == -1] = np.nan
        self.FTm = np.arange(0.05,1.0,0.05)
        
    def __repr__(self):
        out = f"{self.section_tag} - W={self.binding_site_size} - m={self.num_regulatory_regions} - s={self.fitness_parameter} - {self.fitness_type} - C={self.distance_classes} - tunneling={self.with_stochastic_tunneling}"
    
        if self.disallow_back_mutations:
            out += " - γ=0"
        else:
            out += " - γ=1"
        if self.require_fixed_order:
            out += " - OF"
        else:
            out += " - OA"

        out += f" - <G_W>={self.expected_waiting_time:.3e}"
        return out
    
    @property
    def gammaO(self):
        out = ""
        if self.disallow_back_mutations:
            out += "γ=0"
        else:
            out += "γ=1"
        if self.require_fixed_order:
            out += " - OF"
        else:
            out += " - OA"
        return out
    
    @property
    def cumulative_x(self):
        trufa = self.quartiles > 0
        return self.quartiles[trufa]

    @property
    def cumulative_y(self):
        trufa = self.quartiles > 0
        return self.FTm[trufa]
