[**VK_NV_low_latency**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency.html) — device extension

## Description

This extension adds the [VkQueryLowLatencySupportNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryLowLatencySupportNV.html) structure, a structure used to query support for NVIDIA Reflex.

Revision 2 adds entry points exposing the legacy NVIDIA Reflex implementation. These are only intended for use by compatibility layers, applications **should** not call these methods directly.

> There is currently no specification language written for this extension. The links to APIs defined by the extension are to stubs that only include generated content such as API declarations and implicit valid usage statements.

## New Commands

- [vkGetLatencyTimingsLegacyNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetLatencyTimingsLegacyNV.html)
- [vkGetSleepStatusLegacyNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSleepStatusLegacyNV.html)
- [vkLatencySleepLegacyNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkLatencySleepLegacyNV.html)
- [vkQueueNotifyOutOfBandLegacyNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueNotifyOutOfBandLegacyNV.html)
- [vkSetLatencyMarkerLegacyNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLatencyMarkerLegacyNV.html)
- [vkSetLatencySleepModeLegacyNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLatencySleepModeLegacyNV.html)
- [vkShutdownLatencyDeviceLegacyNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkShutdownLatencyDeviceLegacyNV.html)

## New Structures

- Extending [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html):

  - [VkQueryLowLatencySupportNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryLowLatencySupportNV.html)

## New Enum Constants

- `VK_NV_LOW_LATENCY_EXTENSION_NAME`
- `VK_NV_LOW_LATENCY_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_QUERY\_LOW\_LATENCY\_SUPPORT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
