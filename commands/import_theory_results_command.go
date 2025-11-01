package commands

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/onsi/say"
)

type TheoryResult struct {
	SectionTag    string
	SectionNumber string
	SectionLine   string
	FunctionLine  string

	PopulationSize          int
	NumRegulatoryRegions    int
	RegulatoryRegionSize    int
	BindingSiteSize         int
	MutationRate            float64
	DistanceClasses         int
	FitnessType             string
	FitnessParameter        float64
	WithStochasticTunneling bool
	DisallowBackMutations   bool
	RequireFixedOrder       bool

	ExpectedWaitingTime float64
	Quartiles           []float64
}

func GenerateImportTheoryResultscommand() say.Command {
	fs := flag.NewFlagSet("", flag.ExitOnError)
	var output string
	fs.StringVar(&output, "output", "", "The path to store the imported theory results")
	return say.Command{
		Name:        "import-theory",
		Description: "Import the passed in .m file and generate json-formatted output for python",
		FlagSet:     fs,
		Run: func(inputFile []string) {
			if len(inputFile) != 1 {
				say.ExitWith("Need exaclty one input file")
			}

			out := os.Stdout
			if output != "" {
				var err error
				out, err = os.Create(output)
				say.ExitIfError("failed to open output file", err)
				defer out.Close()
			}

			input, err := os.ReadFile(inputFile[0])
			say.ExitIfError("failed to read input file", err)

			err = importTheoryResults(input, out)
			say.ExitIfError("failed to import theory results", err)
		},
	}
}

type theorySection struct {
	SectionTag    string
	SectionNumber string
	SectionLine   string
	FunctionLine  string

	Lines []string
}

var RE_SEC = regexp.MustCompile(`^% (\d+\w+\d*)\) `)
var RE_SEC_NUM = regexp.MustCompile(`^% (\d+)\w+\d*\) `)

func importTheoryResults(input []byte, out io.Writer) error {
	lines := strings.Split(string(input), "\n")

	//first we extract sections
	sections := []theorySection{}
	section := theorySection{}
	i := 0
	for i < len(lines) {
		line := strings.Trim(lines[i], " \n\r\t")
		i++
		switch {
		case RE_SEC.MatchString(line):
			//grab the section tag
			section.SectionTag = RE_SEC.FindStringSubmatch(line)[1]
			section.SectionNumber = RE_SEC_NUM.FindStringSubmatch(line)[1]
			section.SectionLine = line
		case strings.HasPrefix(line, "%"):
			//skip comments
		case strings.Contains(line, "waitingtime"):
			//this is the function invocation, we use it to extract parameters
			section.FunctionLine = line
			section.Lines, i = extractSectionLines(lines, i)
			sections = append(sections, section)
		default:
			continue
		}
	}

	results := []TheoryResult{}
	say.Pln("Found %d sections", len(sections))
	for _, section := range sections {
		sectionResults, err := extractResults(section)
		if err != nil {
			return fmt.Errorf("failed to extract section %s: %w", section.SectionLine, err)
		}
		results = append(results, sectionResults...)
	}

	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(results)
}

func extractSectionLines(lines []string, i int) ([]string, int) {
	out := []string{}
	for i < len(lines) {
		line := strings.Trim(lines[i], " \n\r\t")
		i++
		switch {
		case RE_SEC.MatchString(line):
			//we have a new section
			return out, i - 1
		case strings.HasPrefix(line, "%") || line == "":
			//skip comments
		default:
			out = append(out, line)
		}
	}
	return out, i
}

var RE_NUM = regexp.MustCompile(`(\d(\.\d{4})?)|NaN`)
var RE_W = regexp.MustCompile(`W=(\d+)`)
var RE_S = regexp.MustCompile(`s=([\d\.]+)`)
var RE_C = regexp.MustCompile(`C=(\d+)`)
var RE_STOCHASTIC = regexp.MustCompile(`with stochastic`)

var plni = say.Plni

// this assumes the particular details of Ola's latest file
// this will likely need to change in the future
func extractResults(section theorySection) ([]TheoryResult, error) {
	result := TheoryResult{
		SectionTag:           section.SectionTag,
		SectionNumber:        section.SectionNumber,
		SectionLine:          section.SectionLine,
		FunctionLine:         section.FunctionLine,
		PopulationSize:       10000,
		RegulatoryRegionSize: 1000,
		MutationRate:         1e-8,
	}

	plni = func(level uint, format string, args ...any) {}
	data := extractDataForResults(section.Lines)

	results := []TheoryResult{}
	var err error

	requireFixedOrder := map[string]bool{
		"1": false, "2": false, "3": false, "4": false,
		"5": false, "6": false, "7": false, "8": false,
		"9": true, "10": true, "11": true, "12": true,
	}

	disallowBackMutations := map[string]bool{
		"1": false, "2": false, "3": false, "4": false,
		"5": true, "6": false, "7": true, "8": false,
		"9": true, "10": false, "11": true, "12": false,
	}

	fitnessType := map[string]string{
		"1": "Mult", "2": "Mult", "3": "Mult", "4": "Mult",
		"5": "Mult", "6": "Mult", "7": "Final", "8": "Final",
		"9": "Mult", "10": "Mult", "11": "Final", "12": "Final",
	}
	numRegulatoryRegions := map[string]int{
		"1": 1, "2": 1, "3": 1, "4": 1,
		"5": 5, "6": 5, "7": 5, "8": 5,
		"9": 5, "10": 5, "11": 5, "12": 5,
	}
	distanceClasses := map[string]int{
		"1": 3, "2": 3, "3": 3, "4": 3,
		"5": -1, "6": -1, "7": -1, "8": -1,
		"9": -1, "10": -1, "11": -1, "12": -1,
	}

	result.DistanceClasses = distanceClasses[section.SectionNumber]
	if result.DistanceClasses == -1 {
		result.DistanceClasses, err = strconv.Atoi(RE_C.FindStringSubmatch(section.SectionLine)[1])
		if err != nil {
			return nil, fmt.Errorf("failed to extract C: err=%w", err)
		}
	}
	result.FitnessType = fitnessType[section.SectionNumber]
	result.WithStochasticTunneling = RE_STOCHASTIC.MatchString(section.SectionLine)
	result.DisallowBackMutations = disallowBackMutations[section.SectionNumber]
	result.RequireFixedOrder = requireFixedOrder[section.SectionNumber]
	result.BindingSiteSize, err = strconv.Atoi(RE_W.FindStringSubmatch(section.SectionLine)[1])
	if err != nil {
		return nil, fmt.Errorf("failed to extract W: err=%w", err)
	}
	result.FitnessParameter, err = strconv.ParseFloat(RE_S.FindStringSubmatch(section.SectionLine)[1], 64)
	if err != nil {
		return nil, fmt.Errorf("failed to extract s: err=%w", err)
	}
	for m := 1; m <= numRegulatoryRegions[section.SectionNumber]; m++ {
		mResult := result
		mResult.NumRegulatoryRegions = m
		mResult.ExpectedWaitingTime = data["ET"][m-1][0]
		mResult.Quartiles = data["qT"][m-1]
		if len(mResult.Quartiles) != 19 {
			fmt.Println(result.SectionLine)
		}
		results = append(results, mResult)
	}

	return results, nil
}

func extractDataForResults(lines []string) map[string][][]float64 {
	currentVar := ""
	currentMultiplier := 1.0
	corI := 0
	corJ := 0
	data := map[string][][]float64{}
	for _, line := range lines {
		plni(0, line)
		if line == "ET =" {
			plni(1, "Set to ET")
			currentVar = "ET"
			currentMultiplier = 1.0
			data[currentVar] = [][]float64{}
			continue
		} else if line == "qT =" {
			plni(1, "Set to qT")
			currentVar = "qT"
			currentMultiplier = 1.0
			data[currentVar] = [][]float64{}
			continue
		} else if strings.HasPrefix(line, ">> ET(") {
			currentVar = "corET"
			currentMultiplier = 1.0
			corJ = 0
			fmt.Sscanf(line, ">> ET(%d", &corI)
			corI--
			plni(1, "Set to corET: corI=%d, corJ=%d", corI, corJ)
			continue
		} else if strings.HasPrefix(line, ">> qT(") {
			currentVar = "corqT"
			currentMultiplier = 1.0
			if strings.HasPrefix(line, ">> qT(:") {
				corJ = 0
			} else {
				fmt.Sscanf(line, ">> qT(%d", &corJ)
				corJ--
			}
			fmt.Sscanf(strings.Split(line, ",")[1], "%d)", &corI)
			corI--
			plni(1, "Set to corqT: corI=%d, corJ=%d", corI, corJ)
			continue
		}
		if currentVar == "" {
			plni(1, "{{gray}}skip{{/}}")
			continue
		}
		if line == "ans =" {
			plni(1, "{{gray}}skip{{/}}")
			continue
		}
		if strings.HasSuffix(line, "*") {
			fmt.Sscanf(line, "%e *", &currentMultiplier)
			plni(1, "Extract Multiplier: %f", currentMultiplier)
			continue
		}
		if RE_NUM.MatchString(line) && !strings.HasPrefix(line, ">>") {
			numStrings := strings.Split(line, "    ")
			values := []float64{}
			for _, n := range numStrings {
				var f float64
				fmt.Sscanf(n, "%f", &f)
				if math.IsNaN(f) {
					values = append(values, -1)
				} else {
					values = append(values, f*currentMultiplier)
				}
			}
			plni(1, "Extract Values: %v", values)
			switch currentVar {
			case "ET":
				for _, v := range values {
					data[currentVar] = append(data[currentVar], []float64{v})
				}
			case "qT":
				if len(data[currentVar]) == 0 {
					data[currentVar] = make([][]float64, len(values))
				}
				for i, v := range values {
					data[currentVar][i] = append(data[currentVar][i], v)
				}
			case "corET":
				data["ET"][corI][corJ] = values[0]
				corI++
			case "corqT":
				data["qT"][corI][corJ] = values[0]
				corJ++
			}
			continue
		}
		plni(1, "{{gray}}skip unknown{{/}}")
		currentVar = ""
	}
	plni(0, "Data: %v", data)
	return data
}
