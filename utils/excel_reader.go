package utils

import (
	"github.com/360EntSecGroup-Skylar/excelize"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"
)

// IExcelReader 将excel中的每一行读取到结构体中
type IExcelReader interface {
	// NextRow 读取sheet中的下一行，返回(是否为空行, 是否已到最后, error)
	NextRow(obj interface{}) (bool, bool, error)
}

type excelReaderImpl struct {
	IgnoreFirst  bool
	file         *excelize.File
	rows         *excelize.Rows
	readingSheet string
}

// sliceToStruct 结构转换
func (impl *excelReaderImpl) sliceToStruct(values []string, obj interface{}) (bool, error) {
	t := reflect.TypeOf(obj).Elem()
	v := reflect.ValueOf(obj).Elem()
	vLen := len(values)
	isAllEmpty := true
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		indexTag := field.Tag.Get("xlsx")
		if indexTag != "" {
			indexSubs := strings.Split(indexTag, ",")
			subLen := len(indexSubs)
			isRangeFromStart := false
			fieldResult := make([]string, 0)
			preNoneIndex := -1
			for i, s := range indexSubs {
				if s != "" {
					index, err := strconv.Atoi(s)
					if err != nil {
						return true, err
					}
					if vLen > index {
						preNoneIndex = index
						if isRangeFromStart {
							isRangeFromStart = false
							fieldResult = append(fieldResult, values[:index+1]...)
						} else {
							fieldResult = append(fieldResult, values[index])
						}
					}
				} else if i == subLen-1 {
					// 最后一个, 号后的表示往后所有列
					if preNoneIndex >= 0 && vLen > preNoneIndex+1 {
						fieldResult = append(fieldResult, values[preNoneIndex+1:]...)
					}
				} else if i == 0 {
					isRangeFromStart = true
				}
			}

			if len(fieldResult) > 0 {
				if field.Type.Name() == "string" {
					fieldResult[0] = strings.TrimSpace(fieldResult[0])
					if fieldResult[0] != "" {
						isAllEmpty = false
					}
					v.Field(i).Set(reflect.ValueOf(fieldResult[0]))
				} else {
					slice := reflect.MakeSlice(reflect.TypeOf([]string{}), 0, len(fieldResult))
					for _, fieldItem := range fieldResult {
						fieldItem = strings.TrimSpace(fieldItem)
						if fieldItem != "" {
							isAllEmpty = false
						}
						slice = reflect.Append(slice, reflect.ValueOf(fieldItem))
					}
					v.Field(i).Set(slice)
				}
			}
		}
	}
	return isAllEmpty, nil
}

// NextRow 读取下一行
func (impl *excelReaderImpl) NextRow(obj interface{}) (bool, bool, error) {
	rows := impl.rows
	isAllEmpty := true
	var err error
	if rows.Next() {
		row := rows.Columns()
		if len(row) == 0 {
			return true, true, nil
		}

		isAllEmpty, err = impl.sliceToStruct(row, obj)
		if err != nil {
			return true, true, err
		}
		return isAllEmpty, false, nil
	}
	return isAllEmpty, true, nil
}

// MakeExcelReader 创建excel reader实例
func MakeExcelReader(excelFile string, isIgnoreFirst bool, sheetIndex int) (IExcelReader, error) {
	var f *excelize.File
	var err error
	if strings.HasPrefix(excelFile, "http") { //http获取
		resp, err := http.Get(excelFile)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		f, err = excelize.OpenReader(resp.Body)
	} else {
		f, err = excelize.OpenFile(excelFile)
	}
	if err != nil {
		return nil, err
	}
	sheetName := f.GetSheetName(sheetIndex)
	reader := excelReaderImpl{IgnoreFirst: isIgnoreFirst, file: f, readingSheet: sheetName}
	if isIgnoreFirst {
		rows, err := f.Rows(sheetName)
		if err != nil {
			return nil, err
		}
		rows.Next()
		rows.Columns()
		reader.rows = rows
	}
	return &reader, nil
}

// MakeExcelHttpBodyReader 创建excel reader实例
func MakeExcelHttpBodyReader(body io.Reader, isIgnoreFirst bool, sheetIndex int) (IExcelReader, error) {
	f, err := excelize.OpenReader(body)
	if err != nil {
		return nil, err
	}
	sheetName := f.GetSheetName(sheetIndex)
	reader := excelReaderImpl{IgnoreFirst: isIgnoreFirst, file: f, readingSheet: sheetName}
	if isIgnoreFirst {
		rows, err := f.Rows(sheetName)
		if err != nil {
			return nil, err
		}
		rows.Next()
		rows.Columns()
		reader.rows = rows
	}
	return &reader, nil
}
