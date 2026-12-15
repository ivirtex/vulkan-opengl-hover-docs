[**VK_AMD_anti_lag**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_anti_lag.html) — device extension

## Description

This extension automatically paces the CPU to make sure it does not get too far ahead of the GPU, reducing the latency between inputs received and updates on the screen. Additionally, Anti-Lag+ offers applications the ability to inform the driver when input processing begins, in order to align the timing of display updates, enabling even lower latency between receiving input and displaying on the screen.

## New Commands

- [vkAntiLagUpdateAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkAntiLagUpdateAMD.html)

## New Structures

- [VkAntiLagDataAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagDataAMD.html)
- [VkAntiLagPresentationInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagPresentationInfoAMD.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceAntiLagFeaturesAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceAntiLagFeaturesAMD.html)

## New Enums

- [VkAntiLagModeAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagModeAMD.html)
- [VkAntiLagStageAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagStageAMD.html)

## New Enum Constants

- `VK_AMD_ANTI_LAG_EXTENSION_NAME`
- `VK_AMD_ANTI_LAG_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ANTI\_LAG\_DATA\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ANTI\_LAG\_PRESENTATION\_INFO\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_ANTI\_LAG\_FEATURES\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
