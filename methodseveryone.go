package objectsmispformat

import (
	"strings"
	"sync"

	"github.com/av-belyakov/objectsmispformat/internal/supportingfunctions"
)

// ListAttributeTmp временный список атрибутов
type ListAttributeTmp struct {
	attributes         map[int][]AttributeMispFormat
	normalCategory     string
	normalDistribution string
	sync.Mutex
}

type ListAttributeOptions func(*ListAttributeTmp)

// NewListAttributeTmp генерирует временный список атрибутов
func NewListAttributeTmp(opts ...ListAttributeOptions) *ListAttributeTmp {
	attribite := &ListAttributeTmp{
		attributes:         map[int][]AttributeMispFormat{},
		normalCategory:     "Payload delivery",
		normalDistribution: "0",
	}

	for _, opt := range opts {
		opt(attribite)
	}

	return attribite
}

// AddAttribute добавляет атрибуты в список атрибутов
func (la *ListAttributeTmp) AddAttribute(branch string, value any, num int) {
	var (
		t    string = "other"
		objr string = "other"

		err error
	)

	nameIsExist := strings.Contains(branch, "attachment.name")
	hashesIsExist := strings.Contains(branch, "attachment.hashes")

	if !nameIsExist && !hashesIsExist {
		return
	}

	var tmp []AttributeMispFormat
	la.Lock()
	defer la.Unlock()

	if attr, ok := la.attributes[num]; ok {
		tmp = attr
	} else {
		tmp = createNewAttributeMisp()
	}

	if nameIsExist {
		t = "filename"
		objr = "filename"
	}

	if str, ok := value.(string); ok {
		if hashesIsExist {
			if t, _, err = supportingfunctions.CheckStringHash(str); err == nil {
				objr = t
			}
		}

		tmp = append(tmp, AttributeMispFormat{
			Type:           t,
			Value:          str,
			Category:       la.normalCategory,
			Distribution:   la.normalDistribution,
			ObjectRelation: objr,
		})
	}

	la.attributes[num] = tmp
}

// GetListAttribute возвращает список атрибутов
func (la *ListAttributeTmp) GetListAttribute() map[int][]AttributeMispFormat {
	return la.attributes
}

// CleanAttribute очищает временный список атрибутов
func (la *ListAttributeTmp) CleanAttribute() {
	la.Lock()
	defer la.Unlock()

	la.attributes = map[int][]AttributeMispFormat{}
}

func createNewAttributeMisp() []AttributeMispFormat {
	return []AttributeMispFormat{}
}

// WithCategoryForAttribute параметр Category
func WithCategoryForAttribute(v string) ListAttributeOptions {
	return func(lat *ListAttributeTmp) {
		lat.normalCategory = v
	}
}

// WithDistributionForAttribute параметр Distribution
// уровень распределение, это значение отвечает за то кто сможет увидеть это событие после публикации
func WithDistributionForAttribute(v string) ListAttributeOptions {
	return func(lat *ListAttributeTmp) {
		lat.normalDistribution = v
	}
}
