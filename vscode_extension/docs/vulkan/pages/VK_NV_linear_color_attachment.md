[**VK_NV_linear_color_attachment**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_linear_color_attachment.html) — device extension

## Description

This extension expands support for using [VK\_IMAGE\_TILING\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) images as color attachments when all the color attachments in the render pass instance have [VK\_IMAGE\_TILING\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) tiling. This extension adds a new flag bit [VK\_FORMAT\_FEATURE\_2\_LINEAR\_COLOR\_ATTACHMENT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html) that extends the existing [VkFormatFeatureFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html) bits. This flag **can** be set for renderable color formats in the [VkFormatProperties3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties3KHR.html)::`linearTilingFeatures` format properties structure member. Formats with the [VK\_FORMAT\_FEATURE\_2\_LINEAR\_COLOR\_ATTACHMENT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html) flag **may** be used as color attachments as long as all the color attachments in the render pass instance have [VK\_IMAGE\_TILING\_LINEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html) tiling, and the formats their images views are created with have [VkFormatProperties3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties3KHR.html)::`linearTilingFeatures` which include [VK\_FORMAT\_FEATURE\_2\_LINEAR\_COLOR\_ATTACHMENT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html). This extension supports both dynamic rendering and traditional render passes.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceLinearColorAttachmentFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLinearColorAttachmentFeaturesNV.html)

## New Enum Constants

- `VK_NV_LINEAR_COLOR_ATTACHMENT_EXTENSION_NAME`
- `VK_NV_LINEAR_COLOR_ATTACHMENT_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_LINEAR\_COLOR\_ATTACHMENT\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_LINEAR\_COLOR\_ATTACHMENT\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
