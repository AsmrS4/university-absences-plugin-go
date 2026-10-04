package utils

import (
	"strconv"

	wasmplugin "github.com/SuperBotForge/sdk/go-sdk"
)

func GetValidatedParams(http *wasmplugin.HTTPEventData) (map[string]int, error) {
	pagination, err := ConvertPaginationToInt(http)
	if err != nil {
		return nil, err
	}
	if pagination["page"] < 0 {
		return nil, err
	}
	if pagination["size"]-1 <= 0 {
		return nil, err
	}
	return pagination, nil
}

func ConvertPaginationToInt(http *wasmplugin.HTTPEventData) (map[string]int, error) {
	page, err := strconv.Atoi(http.Query["page"])
	if err != nil {
		return nil, err
	}
	size, err := strconv.Atoi(http.Query["size"])
	if err != nil {
		return nil, err
	}
	return map[string]int{
		"page": page - 1,
		"size": size,
	}, nil
}

func ParseMessengerID(ctx *wasmplugin.EventContext, key string) (int64, error) {
	strID := ctx.Param(key)
	id, err := strconv.ParseInt(strID, 10, 64)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func ParseQueryID(ctx *wasmplugin.EventContext, key string) (int64, error) {
	strID := ctx.HTTP.Query[key]
	if strID == "" {
		return 0, nil
	}
	id, err := strconv.ParseInt(strID, 10, 64)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func ParseID(strId string) (int64, error) {
	if strId == "" {
		return 0, nil
	}

	id, err := strconv.ParseInt(strId, 10, 64)
	if err != nil {
		return 0, err
	}
	return id, nil
}
