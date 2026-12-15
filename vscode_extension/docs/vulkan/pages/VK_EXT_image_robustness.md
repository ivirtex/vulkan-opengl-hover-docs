[**VK_EXT_image_robustness**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_robustness.html) — device extension

## Description

This extension adds stricter requirements for how out of bounds reads from images are handled. Rather than returning [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison), most out of bounds reads return R, G, and B values of zero and alpha values of either zero or one. Components not present in the image format may be set to zero or to values based on the format as described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#images-component-substitution](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#images-component-substitution).

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceImageRobustnessFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageRobustnessFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_IMAGE_ROBUSTNESS_EXTENSION_NAME`
- `VK_EXT_IMAGE_ROBUSTNESS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_ROBUSTNESS\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.3

Vulkan APIs in this extension are included in core Vulkan 1.3, with the EXT suffix omitted. External interactions defined by this extension, such as SPIR-V token names, retain their original names. The original Vulkan API names are still available as aliases of the core functionality.

## Examples

None.
