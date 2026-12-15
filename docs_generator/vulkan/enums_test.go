package vulkan

import (
	"strings"
	"testing"
)

func TestEnumHovers(t *testing.T) {
	reg, err := readRegistry(strings.NewReader(`<registry>
		<types><type name="VkExample"><member values="VK_STRUCTURE_TYPE_EXAMPLE"/></type></types>
		<enums name="VkResult" type="enum">
			<enum name="VK_ERROR_EXAMPLE" value="-42"/>
			<enum name="VK_RESERVED" value="-43"/>
		</enums>
		<enums name="VkStructureType" type="enum"/>
		<enums name="VkExampleFlagBits2" type="bitmask" bitwidth="64"/>
		<extensions><extension><require>
			<enum name="VK_ERROR_EXAMPLE_EXT" alias="VK_ERROR_EXAMPLE"/>
			<enum name="VK_EXAMPLE_BIT_KHR" alias="VK_EXAMPLE_BIT"/>
		</require></extension></extensions>
	</registry>`))
	if err != nil {
		t.Fatal(err)
	}
	pages := map[string]string{
		"VkResult": `- [VK\_ERROR\_EXAMPLE](VkResult.html) A failure.
- [VK\_OTHER](VkResult.html) Unrelated.
// Provided by VK_VERSION_1_0
typedef enum VkResult {
    VK_ERROR_EXAMPLE = -42,
    // Provided by VK_EXT_example
    VK_ERROR_EXAMPLE_EXT = VK_ERROR_EXAMPLE,
} VkResult;`,
		"VkStructureType": `// Provided by VK_VERSION_1_0
typedef enum VkStructureType {
    VK_STRUCTURE_TYPE_EXAMPLE = 42,
} VkStructureType;`,
		"VkExampleFlagBits2": `// Provided by VK_VERSION_1_3
static const VkExampleFlagBits2 VK_EXAMPLE_BIT = 0x8000000000000000ULL;
// Provided by VK_KHR_example
static const VkExampleFlagBits2 VK_EXAMPLE_BIT_KHR = 0x8000000000000000ULL;
- [VK\_EXAMPLE\_BIT](a.html) specifies these stages:

  - Stage A
  - Stage B
- [VK\_OTHER](a.html) Unrelated.`,
	}
	hovers, err := reg.hovers(pages)
	if err != nil {
		t.Fatal(err)
	}
	if len(hovers) != 5 || hovers["VK_RESERVED"] != "" {
		t.Fatalf("unexpected enum coverage: %v", hovers)
	}
	for name, want := range map[string][]string{
		"VK_ERROR_EXAMPLE":          {"= -42", "VkResult.html", "Vulkan 1.0", "A failure."},
		"VK_ERROR_EXAMPLE_EXT":      {"= -42", "VK_EXT_example", "Alias of `VK_ERROR_EXAMPLE`", "A failure."},
		"VK_STRUCTURE_TYPE_EXAMPLE": {"`sType`", "VkExample.html"},
		"VK_EXAMPLE_BIT":            {"= 0x8000000000000000ULL", "Vulkan 1.3", "Specifies these stages", "Stage B"},
		"VK_EXAMPLE_BIT_KHR":        {"= 0x8000000000000000ULL", "VK_KHR_example", "Alias of `VK_EXAMPLE_BIT`", "Stage B"},
	} {
		for _, part := range want {
			if !strings.Contains(hovers[name], part) || strings.Contains(hovers[name], "Unrelated") {
				t.Errorf("%s: expected %q in %s", name, part, hovers[name])
			}
		}
	}
	reg.aliases["VK_ERROR_EXAMPLE"] = "VK_ERROR_EXAMPLE_EXT"
	if _, err := reg.hovers(pages); err == nil {
		t.Error("accepted a circular alias")
	}
}
