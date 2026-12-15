[**VK_ARM_performance_counters_by_region**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_performance_counters_by_region.html) — device extension

## Description

This extension provides the ability to capture performance counters per region ('tile').

It exposes an enumeration of the available counters, and a way to request counters to be captured per render pass instance.

## New Commands

- [vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceQueueFamilyPerformanceCountersByRegionARM.html)

## New Structures

- [VkPerformanceCounterARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterARM.html)
- [VkPerformanceCounterDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterDescriptionARM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePerformanceCountersByRegionFeaturesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerformanceCountersByRegionFeaturesARM.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDevicePerformanceCountersByRegionPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePerformanceCountersByRegionPropertiesARM.html)
- Extending [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html), [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html):

  - [VkRenderPassPerformanceCountersByRegionBeginInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassPerformanceCountersByRegionBeginInfoARM.html)

## New Bitmasks

- [VkPerformanceCounterDescriptionFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceCounterDescriptionFlagsARM.html)

## New Enum Constants

- `VK_ARM_PERFORMANCE_COUNTERS_BY_REGION_EXTENSION_NAME`
- `VK_ARM_PERFORMANCE_COUNTERS_BY_REGION_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PERFORMANCE\_COUNTER\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PERFORMANCE\_COUNTER\_DESCRIPTION\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PERFORMANCE\_COUNTERS\_BY\_REGION\_FEATURES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PERFORMANCE\_COUNTERS\_BY\_REGION\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_PERFORMANCE\_COUNTERS\_BY\_REGION\_BEGIN\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
