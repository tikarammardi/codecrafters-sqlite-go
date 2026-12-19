package main

func excludeTable(tables []string, tableName string) []string {
	result := make([]string, 0, len(tables))

	for _, table := range tables {
		if table == tableName {
			continue
		}
		result = append(result, table)
	}
	return result
}
