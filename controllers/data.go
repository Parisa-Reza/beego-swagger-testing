
package controllers

import (
	"encoding/csv"
	"fmt"
	"os"

	beego "github.com/beego/beego/v2/server/web"
)

type DataController struct {
	beego.Controller
}

type DataItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// GetAll
// @Title Get CSV Data
// @Description Reads data from the local CSV file and returns 3 records
// @Success 200 {array} controllers.DataItem
// @router / [get]
func (c *DataController) GetAll() {
	// Try the standard relative path first, then fall back to root-relative
	csvPath := "data/records.csv"
	
	fmt.Println("Beego is reading CSV from path:", csvPath)

	file, err := os.Open(csvPath)
	if err != nil {
		// If it fails, let's see exactly what directory Beego is stuck in
		wd, _ := os.Getwd()
		fmt.Printf("ERROR: Cannot find CSV. Current Working Dir: %s\n", wd)
		
		c.Data["json"] = map[string]string{
			"error": "Could not open CSV file",
			"details": err.Error(),
			"current_working_dir": wd,
		}
		c.ServeJSON()
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("ERROR parsing CSV rows:", err)
		c.Data["json"] = map[string]string{"error": "CSV parsing failed"}
		c.ServeJSON()
		return
	}

	var dataList []DataItem
	if len(records) > 1 {
		for _, row := range records[1:] {
			if len(row) >= 3 {
				dataList = append(dataList, DataItem{
					ID:   row[0],
					Name: row[1],
					Role: row[2],
				})
			}
		}
	}

	// This sends the data directly back to Swagger UI
	c.Data["json"] = dataList
	c.ServeJSON()
}