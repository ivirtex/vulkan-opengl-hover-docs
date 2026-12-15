[**VK_EXT_fragment_density_map2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map2.html) — device extension

## Description

This extension adds additional features and properties to `VK_EXT_fragment_density_map` in order to reduce fragment density map host latency as well as improved queries for subsampled sampler implementation-dependent behavior.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceFragmentDensityMap2FeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMap2FeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceFragmentDensityMap2PropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMap2PropertiesEXT.html)

## New Enum Constants

- `VK_EXT_FRAGMENT_DENSITY_MAP_2_EXTENSION_NAME`
- `VK_EXT_FRAGMENT_DENSITY_MAP_2_SPEC_VERSION`
- Extending [VkImageViewCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html):

  - [VK\_IMAGE\_VIEW\_CREATE\_FRAGMENT\_DENSITY\_MAP\_DEFERRED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_DENSITY\_MAP\_2\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_DENSITY\_MAP\_2\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Examples

### Additional Limits for Subsampling

Some implementations may not support subsampled samplers if certain implementation limits are not observed by the app. [VkPhysicalDeviceFragmentDensityMap2PropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMap2PropertiesEXT.html) provides additional limits to require apps remain within these boundaries if they wish to use subsampling.

### Improved Host Latency

By default, the fragment density map is locked by the host for reading between [vkCmdBeginRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass.html) during recording and [VK\_PIPELINE\_STAGE\_FRAGMENT\_DENSITY\_PROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) during draw execution.

This can introduce large latency for certain use cases between recording the frame and displaying the frame. Apps may wish to modify the fragment density map just before draw execution.

[VK\_IMAGE\_VIEW\_CREATE\_FRAGMENT\_DENSITY\_MAP\_DEFERRED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html) is intended to help address this for implementations that do not support the [`fragmentDensityMapDynamic`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-fragmentDensityMapDynamic) feature by deferring the start of the locked range to [vkEndCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkEndCommandBuffer.html).

```c++
// Create view for fragment density map
VkImageViewCreateInfo createInfo =
{
   .sType = VK_STRUCTURE_TYPE_IMAGE_VIEW_CREATE_INFO,
   // ...
   .viewType = VK_IMAGE_VIEW_CREATE_FRAGMENT_DENSITY_MAP_DEFERRED_BIT_EXT,
   .format = fdmImage, // Created with VK_IMAGE_USAGE_FRAGMENT_DENSITY_MAP_BIT_EXT
   // ...
};

// ...

// Begin fragment density map render pass with deferred view.
// By default, fdmImage must not be modified after this call
// unless view is created with the FDM dynamic or deferred flags.
vkCmdBeginRenderPass(commandBuffer, pRenderPassBegin, contents);

// ...

vkCmdEndRenderPass(VkCommandBuffer commandBuffer);

// Can keep making modifications to deferred fragment density maps
// while recording commandBuffer ...

result = vkEndCommandBuffer(commandBuffer);

// Must now freeze modifying fdmImage until after the
// VK_PIPELINE_STAGE_FRAGMENT_DENSITY_PROCESS_BIT_EXT of
// the last executing draw that uses the fdmImage in the
// last submit of commandBuffer.
```
