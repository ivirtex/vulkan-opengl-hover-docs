[**VK_AMD_memory_overallocation_behavior**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_memory_overallocation_behavior.html) — device extension

## Description

This extension allows controlling whether explicit overallocation beyond the device memory heap sizes (reported by [VkPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html)) is allowed or not. Overallocation may lead to performance loss and is not supported for all platforms.

## New Structures

- Extending [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkDeviceMemoryOverallocationCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryOverallocationCreateInfoAMD.html)

## New Enums

- [VkMemoryOverallocationBehaviorAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryOverallocationBehaviorAMD.html)

## New Enum Constants

- `VK_AMD_MEMORY_OVERALLOCATION_BEHAVIOR_EXTENSION_NAME`
- `VK_AMD_MEMORY_OVERALLOCATION_BEHAVIOR_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DEVICE\_MEMORY\_OVERALLOCATION\_CREATE\_INFO\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
