[**VK_EXT_robustness2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_robustness2.html) — device extension

## Description

This extension adds stricter requirements for how out of bounds reads and writes are handled. Most accesses **must** be tightly bounds-checked, out of bounds writes **must** be discarded, out of bound reads **must** return zero. Rather than allowing multiple possible (0,0,0,x) vectors, the out of bounds values are treated as zero, and then missing components are inserted based on the format as described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#images-component-substitution](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#images-component-substitution) and [vertex input attribute extraction](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fxvertex-input-extraction).

These additional requirements **may** be expensive on some implementations, and should only be enabled when truly necessary.

This extension also adds support for “null descriptors”, where [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) **can** be used instead of a valid handle. Accesses to null descriptors have well-defined behavior, and do not rely on robustness.

## Promotion to `VK_KHR_robustness2`

All functionality in this extension is included in `VK_KHR_robustness2`, with the suffix changed to KHR. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceRobustness2FeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRobustness2FeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceRobustness2PropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRobustness2PropertiesEXT.html)

## New Enum Constants

- `VK_EXT_ROBUSTNESS_2_EXTENSION_NAME`
- `VK_EXT_ROBUSTNESS_2_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_ROBUSTNESS\_2\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_ROBUSTNESS\_2\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Examples

None.
