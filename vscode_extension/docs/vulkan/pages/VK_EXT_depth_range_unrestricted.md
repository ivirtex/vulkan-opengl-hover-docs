[**VK_EXT_depth_range_unrestricted**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_depth_range_unrestricted.html) — device extension

## Description

This extension removes the [VkViewport](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewport.html) `minDepth` and `maxDepth` restrictions that the values must be between `0.0` and `1.0`, inclusive. It also removes the same restriction on [VkPipelineDepthStencilStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateInfo.html) `minDepthBounds` and `maxDepthBounds`. Finally it removes the restriction on the `depth` value in [VkClearDepthStencilValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearDepthStencilValue.html).

## New Enum Constants

- `VK_EXT_DEPTH_RANGE_UNRESTRICTED_EXTENSION_NAME`
- `VK_EXT_DEPTH_RANGE_UNRESTRICTED_SPEC_VERSION`
