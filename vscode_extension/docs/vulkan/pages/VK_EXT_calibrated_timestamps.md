[**VK_EXT_calibrated_timestamps**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_calibrated_timestamps.html) — device extension

## Description

This extension provides an interface to query calibrated timestamps obtained quasi simultaneously from two time domains.

## Promotion to `VK_KHR_calibrated_timestamps`

All functionality in this extension is included in `VK_KHR_calibrated_timestamps`, with the suffix changed to KHR. The original enum names are still available as aliases of the KHR functionality.

## New Commands

- [vkGetCalibratedTimestampsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCalibratedTimestampsEXT.html)
- [vkGetPhysicalDeviceCalibrateableTimeDomainsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceCalibrateableTimeDomainsEXT.html)

## New Structures

- [VkCalibratedTimestampInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCalibratedTimestampInfoEXT.html)

## New Enums

- [VkTimeDomainEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html)

## New Enum Constants

- `VK_EXT_CALIBRATED_TIMESTAMPS_EXTENSION_NAME`
- `VK_EXT_CALIBRATED_TIMESTAMPS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_CALIBRATED\_TIMESTAMP\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkTimeDomainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainKHR.html):

  - [VK\_TIME\_DOMAIN\_CLOCK\_MONOTONIC\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html)
  - [VK\_TIME\_DOMAIN\_CLOCK\_MONOTONIC\_RAW\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html)
  - [VK\_TIME\_DOMAIN\_DEVICE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html)
  - [VK\_TIME\_DOMAIN\_QUERY\_PERFORMANCE\_COUNTER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimeDomainEXT.html)
