[**VK_AMD_gpa_interface**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html) — device extension

## Description

This extension adds GPU Performance API (GPA) interface support for accessing GPU global performance counters, streaming performance monitors (SPM), and thread traces (SQTT), on AMD Radeon™ GPUs.

## New Object Types

- [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html)

## New Commands

- [vkCmdBeginGpaSampleAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginGpaSampleAMD.html)
- [vkCmdBeginGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginGpaSessionAMD.html)
- [vkCmdCopyGpaSessionResultsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyGpaSessionResultsAMD.html)
- [vkCmdEndGpaSampleAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndGpaSampleAMD.html)
- [vkCmdEndGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndGpaSessionAMD.html)
- [vkCreateGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateGpaSessionAMD.html)
- [vkDestroyGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyGpaSessionAMD.html)
- [vkGetGpaDeviceClockInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetGpaDeviceClockInfoAMD.html)
- [vkGetGpaSessionResultsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetGpaSessionResultsAMD.html)
- [vkGetGpaSessionStatusAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetGpaSessionStatusAMD.html)
- [vkResetGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetGpaSessionAMD.html)
- [vkSetGpaDeviceClockModeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetGpaDeviceClockModeAMD.html)

## New Structures

- [VkGpaDeviceClockModeInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeInfoAMD.html)
- [VkGpaDeviceGetClockInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceGetClockInfoAMD.html)
- [VkGpaPerfBlockPropertiesAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockPropertiesAMD.html)
- [VkGpaPerfCounterAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfCounterAMD.html)
- [VkGpaSampleBeginInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleBeginInfoAMD.html)
- [VkGpaSessionCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionCreateInfoAMD.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceGpaFeaturesAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGpaFeaturesAMD.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceGpaProperties2AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGpaProperties2AMD.html)
  - [VkPhysicalDeviceGpaPropertiesAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGpaPropertiesAMD.html)

## New Enums

- [VkGpaDeviceClockModeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaDeviceClockModeAMD.html)
- [VkGpaPerfBlockAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockAMD.html)
- [VkGpaSampleTypeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleTypeAMD.html)
- [VkGpaSqShaderStageFlagBitsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagBitsAMD.html)

## New Bitmasks

- [VkGpaPerfBlockPropertiesFlagsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockPropertiesFlagsAMD.html)
- [VkGpaSqShaderStageFlagsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSqShaderStageFlagsAMD.html)
- [VkPhysicalDeviceGpaPropertiesFlagsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGpaPropertiesFlagsAMD.html)

## New Enum Constants

- `VK_AMD_GPA_INTERFACE_EXTENSION_NAME`
- `VK_AMD_GPA_INTERFACE_SPEC_VERSION`
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_GPA\_SESSION\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_GPA\_DEVICE\_CLOCK\_MODE\_INFO\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_GPA\_DEVICE\_GET\_CLOCK\_INFO\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_GPA\_SAMPLE\_BEGIN\_INFO\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_GPA\_SESSION\_CREATE\_INFO\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_GPA\_FEATURES\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_GPA\_PROPERTIES\_2\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_GPA\_PROPERTIES\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
