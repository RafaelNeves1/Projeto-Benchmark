//go:build ignore
// +build ignore

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type result struct {
	nsPerOp float64
	opsPerS float64
	sPerOp  float64
}

type summary struct {
	name string
	runs []result
}

type cpuInfoStruct struct {
	Name                      string `json:"Name"`
	NumberOfCores             int    `json:"NumberOfCores"`
	NumberOfLogicalProcessors int    `json:"NumberOfLogicalProcessors"`
}

func main() {
	runs := 10
	results := make(map[string]*summary)

	printMachineInfo()

	re := regexp.MustCompile(`^(Benchmark[^\s-]+)-\d+\s+\d+\s+([0-9.]+)\s+ns/op(?:\s+([0-9.]+)\s+ops/s)?(?:\s+([0-9.eE+-]+)\s+s/op)?`)

	for i := 1; i <= runs; i++ {
		fmt.Printf("\n========== CICLO %d =========\n", i)
		out, err := exec.Command("go", "test", "-run", "^$", "-bench", "Benchmark", "-benchtime", "1s").CombinedOutput()
		if err != nil {
			fmt.Fprintf(os.Stderr, "erro ao executar benchmark: %v\n%v\n", err, string(out))
			os.Exit(1)
		}

		scanner := bufio.NewScanner(strings.NewReader(string(out)))
		for scanner.Scan() {
			line := scanner.Text()
			match := re.FindStringSubmatch(line)
			if match == nil {
				continue
			}

			name := match[1]
			nsOp, _ := strconv.ParseFloat(match[2], 64)
			opsS := 0.0
			if len(match) > 3 && match[3] != "" {
				opsS, _ = strconv.ParseFloat(match[3], 64)
			}
			sOp := 0.0
			if len(match) > 4 && match[4] != "" {
				sOp, _ = strconv.ParseFloat(match[4], 64)
			}

			if _, ok := results[name]; !ok {
				results[name] = &summary{name: name}
			}
			results[name].runs = append(results[name].runs, result{nsPerOp: nsOp, opsPerS: opsS, sPerOp: sOp})

			fmt.Printf("  %-30s | %.2f ns/op | %.0f ops/s | %.9f s/op\n", name, nsOp, opsS, sOp)
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "erro ao ler saída do benchmark: %v\n", err)
			os.Exit(1)
		}
	}

	fmt.Println("\n\n========== GERANDO RELATÓRIO ==========")
	if err := writeXLSX("benchmark_results.xlsx", results, runs); err != nil {
		fmt.Fprintf(os.Stderr, "erro ao escrever benchmark_results.xlsx: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✓ Relatório gerado: benchmark_results.xlsx")
}

func writeXLSX(path string, results map[string]*summary, runs int) error {
	f := excelize.NewFile()
	sheet := "Resultados"
	f.SetSheetName("Sheet1", sheet)

	head := []interface{}{"Benchmark", "Média ns/op", "Média ops/s", "Média s/op"}
	for i := 1; i <= runs; i++ {
		head = append(head,
			fmt.Sprintf("Execução %d ns/op", i),
			fmt.Sprintf("Execução %d ops/s", i),
			fmt.Sprintf("Execução %d s/op", i),
		)
	}

	if err := f.SetSheetRow(sheet, "A1", &head); err != nil {
		return err
	}

	names := make([]string, 0, len(results))
	for name := range results {
		names = append(names, name)
	}
	sort.Strings(names)

	rowIndex := 2
	for _, name := range names {
		summary := results[name]
		totalNs := 0.0
		totalOps := 0.0
		totalS := 0.0
		row := []interface{}{summary.name}
		for _, r := range summary.runs {
			totalNs += r.nsPerOp
			totalOps += r.opsPerS
			totalS += r.sPerOp
			row = append(row, r.nsPerOp, r.opsPerS, r.sPerOp)
		}
		count := float64(len(summary.runs))
		avgNs := 0.0
		avgOps := 0.0
		avgS := 0.0
		if count > 0 {
			avgNs = totalNs / count
			avgOps = totalOps / count
			avgS = totalS / count
		}
		row = append([]interface{}{summary.name, avgNs, avgOps, avgS}, row[1:]...)

		axis := fmt.Sprintf("A%d", rowIndex)
		if err := f.SetSheetRow(sheet, axis, &row); err != nil {
			return err
		}
		rowIndex++
	}

	if err := f.AutoFilter(sheet, "A1:AM100", []excelize.AutoFilterOptions{}); err == nil {
		// Filter aplicado com sucesso
	}

	if err := f.SetColWidth(sheet, "A", "A", 35); err != nil {
		return err
	}
	if err := f.SetColWidth(sheet, "B", "AM", 16); err != nil {
		return err
	}

	return f.SaveAs(path)
}

func printMachineInfo() {
	fmt.Println("==================================================")
	fmt.Println(" Configurações da máquina e do Go")
	fmt.Println("==================================================")
	fmt.Printf("Sistema Operacional: %s\n", runtime.GOOS)
	fmt.Printf("Arquitetura: %s\n", runtime.GOARCH)
	fmt.Printf("Versão do Go: %s\n", runtime.Version())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
	fmt.Printf("Núcleos lógicos: %d\n", runtime.NumCPU())

	cpuName, physicalCores, logicalCores, cpuErr := getCPUInfo()
	if cpuErr == nil {
		fmt.Printf("Processador: %s\n", cpuName)
		fmt.Printf("Cores físicos: %d\n", physicalCores)
		fmt.Printf("Cores lógicos: %d\n", logicalCores)
	} else {
		fmt.Printf("Processador: não disponível (%v)\n", cpuErr)
	}

	ramTotal, ramErr := getTotalMemory()
	if ramErr == nil {
		fmt.Printf("Memória RAM total: %s\n", ramTotal)
	} else {
		fmt.Printf("Memória RAM total: não disponível (%v)\n", ramErr)
	}
	fmt.Println("==================================================")
}

func getCPUInfo() (string, int, int, error) {
	if runtime.GOOS != "windows" {
		return "não disponível neste SO", 0, runtime.NumCPU(), nil
	}

	name, cores, logical, err := getCPUInfoWMIC()
	if err == nil {
		return name, cores, logical, nil
	}

	name, cores, logical, err2 := getCPUInfoPowerShell()
	if err2 == nil {
		return name, cores, logical, nil
	}

	return "", 0, 0, fmt.Errorf("wmic: %v; powershell: %v", err, err2)
}

func getCPUInfoWMIC() (string, int, int, error) {
	out, err := exec.Command("wmic", "cpu", "get", "Name,NumberOfCores,NumberOfLogicalProcessors", "/format:list").Output()
	if err != nil {
		return "", 0, 0, err
	}

	info := parseWMICListOutput(string(out))
	name := strings.TrimSpace(info["Name"])
	cores, _ := strconv.Atoi(strings.TrimSpace(info["NumberOfCores"]))
	logical, _ := strconv.Atoi(strings.TrimSpace(info["NumberOfLogicalProcessors"]))
	if name == "" {
		name = "desconhecido"
	}
	if cores == 0 {
		cores = runtime.NumCPU()
	}
	if logical == 0 {
		logical = runtime.NumCPU()
	}
	return name, cores, logical, nil
}

func getCPUInfoPowerShell() (string, int, int, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", "Get-CimInstance Win32_Processor | Select-Object Name,NumberOfCores,NumberOfLogicalProcessors | ConvertTo-Json")
	out, err := cmd.Output()
	if err != nil {
		return "", 0, 0, err
	}

	var cpuInfo cpuInfoStruct
	if err := json.Unmarshal(out, &cpuInfo); err == nil {
		return normalizeCPUInfo(cpuInfo)
	}

	var cpuInfos []cpuInfoStruct
	if err := json.Unmarshal(out, &cpuInfos); err != nil {
		return "", 0, 0, err
	}
	if len(cpuInfos) == 0 {
		return "", 0, 0, fmt.Errorf("nenhum processador encontrado")
	}
	return normalizeCPUInfo(cpuInfos[0])
}

func normalizeCPUInfo(info cpuInfoStruct) (string, int, int, error) {
	name := info.Name
	if name == "" {
		name = "desconhecido"
	}
	cores := info.NumberOfCores
	if cores == 0 {
		cores = runtime.NumCPU()
	}
	logical := info.NumberOfLogicalProcessors
	if logical == 0 {
		logical = runtime.NumCPU()
	}
	return name, cores, logical, nil
}

func getTotalMemory() (string, error) {
	if runtime.GOOS != "windows" {
		return "não disponível neste SO", nil
	}

	value, err := getTotalMemoryWMIC()
	if err == nil {
		return value, nil
	}

	return getTotalMemoryPowerShell()
}

func getTotalMemoryWMIC() (string, error) {
	out, err := exec.Command("wmic", "computersystem", "get", "TotalPhysicalMemory", "/format:list").Output()
	if err != nil {
		return "", err
	}
	info := parseWMICListOutput(string(out))
	bytesStr := strings.TrimSpace(info["TotalPhysicalMemory"])
	if bytesStr == "" {
		return "desconhecido", nil
	}
	bytesValue, err := strconv.ParseUint(bytesStr, 10, 64)
	if err != nil {
		return "", err
	}
	return formatBytes(bytesValue), nil
}

func getTotalMemoryPowerShell() (string, error) {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", "Get-CimInstance Win32_ComputerSystem | Select-Object -ExpandProperty TotalPhysicalMemory")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	bytesStr := strings.TrimSpace(string(out))
	if bytesStr == "" {
		return "desconhecido", nil
	}
	bytesValue, err := strconv.ParseUint(bytesStr, 10, 64)
	if err != nil {
		return "", err
	}
	return formatBytes(bytesValue), nil
}

func parseWMICListOutput(output string) map[string]string {
	info := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, "=") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			info[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return info
}

func formatBytes(bytes uint64) string {
	const gb = 1024 * 1024 * 1024
	if bytes%gb == 0 {
		return fmt.Sprintf("%d GB", bytes/gb)
	}
	return fmt.Sprintf("%.1f GB", float64(bytes)/float64(gb))
}
