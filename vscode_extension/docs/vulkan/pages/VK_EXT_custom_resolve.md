[**VK_EXT_custom_resolve**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_custom_resolve.html) — device extension

## Description

This extension provides functionality for using shaders to resolve multisample rendering attachments.

It builds upon mechanics introduced by VK\_QCOM\_render\_pass\_shader\_resolve, additionally adding support for dynamic rendering.

## New Commands

If [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- [vkCmdBeginCustomResolveEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginCustomResolveEXT.html)

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceCustomResolveFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCustomResolveFeaturesEXT.html)

If [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- [VkBeginCustomResolveInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBeginCustomResolveInfoEXT.html)
- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html), [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html):

  - [VkCustomResolveCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCustomResolveCreateInfoEXT.html)

## New Enum Constants

- `VK_EXT_CUSTOM_RESOLVE_EXTENSION_NAME`
- `VK_EXT_CUSTOM_RESOLVE_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_CUSTOM\_RESOLVE\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSubpassDescriptionFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html):

  - [VK\_SUBPASS\_DESCRIPTION\_CUSTOM\_RESOLVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html)
  - [VK\_SUBPASS\_DESCRIPTION\_FRAGMENT\_REGION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html)

If [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkRenderingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBits.html):

  - [VK\_RENDERING\_CUSTOM\_RESOLVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)
  - [VK\_RENDERING\_FRAGMENT\_REGION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)
- Extending [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html):

  - [VK\_RESOLVE\_MODE\_CUSTOM\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BEGIN\_CUSTOM\_RESOLVE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_CUSTOM\_RESOLVE\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
