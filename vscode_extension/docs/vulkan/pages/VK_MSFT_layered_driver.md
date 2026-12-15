[**VK_MSFT_layered_driver**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MSFT_layered_driver.html) — device extension

## Description

This extension adds new physical device properties to allow applications and the Vulkan ICD loader to understand when a physical device is implemented as a layered driver on top of another underlying API.

## New Structures

- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceLayeredDriverPropertiesMSFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredDriverPropertiesMSFT.html)

## New Enums

- [VkLayeredDriverUnderlyingApiMSFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayeredDriverUnderlyingApiMSFT.html)

## New Enum Constants

- `VK_MSFT_LAYERED_DRIVER_EXTENSION_NAME`
- `VK_MSFT_LAYERED_DRIVER_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_LAYERED\_DRIVER\_PROPERTIES\_MSFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Examples

None.
