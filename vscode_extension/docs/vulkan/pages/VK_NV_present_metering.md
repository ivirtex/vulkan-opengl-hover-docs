[**VK_NV_present_metering**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_present_metering.html) — device extension

## Description

This extension is used to evenly meter presents.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePresentMeteringFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePresentMeteringFeaturesNV.html)
- Extending [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html):

  - [VkSetPresentConfigNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSetPresentConfigNV.html)

## New Enum Constants

- `VK_NV_PRESENT_METERING_EXTENSION_NAME`
- `VK_NV_PRESENT_METERING_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PRESENT\_METERING\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SET\_PRESENT\_CONFIG\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
