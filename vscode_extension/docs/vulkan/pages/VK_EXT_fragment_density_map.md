[**VK_EXT_fragment_density_map**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map.html) — device extension

## Description

This extension allows an application to specify areas of the render target where the fragment shader may be invoked fewer times. These fragments are broadcasted out to multiple pixels to cover the render target.

The primary use of this extension is to reduce workloads in areas where lower quality may not be perceived such as the distorted edges of a lens or the periphery of a user’s gaze.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceFragmentDensityMapFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMapFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceFragmentDensityMapPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMapPropertiesEXT.html)
- Extending [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html), [VkRenderPassCreateInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo2.html):

  - [VkRenderPassFragmentDensityMapCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassFragmentDensityMapCreateInfoEXT.html)

If [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) or [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) is supported:

- Extending [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html):

  - [VkRenderingFragmentDensityMapAttachmentInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFragmentDensityMapAttachmentInfoEXT.html)

## New Enum Constants

- `VK_EXT_FRAGMENT_DENSITY_MAP_EXTENSION_NAME`
- `VK_EXT_FRAGMENT_DENSITY_MAP_SPEC_VERSION`
- Extending [VkAccessFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html):

  - [VK\_ACCESS\_FRAGMENT\_DENSITY\_MAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html)
- Extending [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

  - [VK\_FORMAT\_FEATURE\_FRAGMENT\_DENSITY\_MAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_SUBSAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_FRAGMENT\_DENSITY\_MAP\_OPTIMAL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html):

  - [VK\_IMAGE\_USAGE\_FRAGMENT\_DENSITY\_MAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- Extending [VkImageViewCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html):

  - [VK\_IMAGE\_VIEW\_CREATE\_FRAGMENT\_DENSITY\_MAP\_DYNAMIC\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html)
- Extending [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html):

  - [VK\_PIPELINE\_STAGE\_FRAGMENT\_DENSITY\_PROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
- Extending [VkSamplerCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html):

  - [VK\_SAMPLER\_CREATE\_SUBSAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html)
  - [VK\_SAMPLER\_CREATE\_SUBSAMPLED\_COARSE\_RECONSTRUCTION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_DENSITY\_MAP\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_DENSITY\_MAP\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_FRAGMENT\_DENSITY\_MAP\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_FRAGMENT\_DENSITY\_MAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)

If [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) or [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) is supported:

- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_RENDERING\_FRAGMENT\_DENSITY\_MAP\_ATTACHMENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
  - [VK\_PIPELINE\_RASTERIZATION\_STATE\_CREATE\_FRAGMENT\_DENSITY\_MAP\_ATTACHMENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_RENDERING\_FRAGMENT\_DENSITY\_MAP\_ATTACHMENT\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New or Modified Built-In Variables

- [`FragInvocationCountEXT`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-fraginvocationcount)
- [`FragSizeEXT`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-builtin-variables-fragsize)

## New SPIR-V Capabilities

- [`FragmentDensityEXT`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-FragmentDensityEXT)

## Examples

### Fragment Density Map

An image can be bound as a fragment density map attachment to a render pass. This image contains normalized (x, y) float component fragment density values for regions of the framebuffer that will be used in rasterization for every subpass. A float component ranges from (0.0, 1.0] where 1.0 means full density along that axis. Implementations [use these values as hints](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragmentdensitymapops) to optimize rendering in areas of low density. Subpass color and depth attachments can be created as subsampled, which can help to further optimize rendering in areas of low density.

The density map image can be modified by the application until calling `vkCmdBeginRenderPass` for the render pass that uses the image. If [VK\_IMAGE\_VIEW\_CREATE\_FRAGMENT\_DENSITY\_MAP\_DYNAMIC\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateFlagBits.html) is used, then the application can modify the image until the device reads it during [VK\_PIPELINE\_STAGE\_FRAGMENT\_DENSITY\_PROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html).

```c++
// Create fragment density map
VkImageCreateInfo imageCreateInfo =
{
   .sType = VK_STRUCTURE_TYPE_IMAGE_CREATE_INFO,
   .pNext = nullptr,
   .flags = 0,
   .imageType = VK_IMAGE_TYPE_2D,    // Must be 2D
   .format = VK_FORMAT_R8G8_UNORM,   // Must have VK_FORMAT_FEATURE_FRAGMENT_DENSITY_MAP_BIT_EXT
   .extend = {64, 64, 1},
   .mipLevels = 1,
   .arrayLayers = 2,                 // 1 for each multiview view
   .samples = VK_SAMPLE_COUNT_1_BIT, // Must be 1x MSAA
   .tiling = tiling,
   .usage = VK_IMAGE_USAGE_FRAGMENT_DENSITY_MAP_BIT_EXT,
   // ...
};

vkCreateImage(device, &imageCreateInfo, nullptr, &fdmImage);

VkImageViewCreateInfo viewCreateInfo =
{
   .sType = VK_STRUCTURE_TYPE_IMAGE_VIEW_CREATE_INFO,
   .pNext = nullptr,
   .flags = 0,                      // VkImageViewCreateFlags
   .image = fdmImage,
   .viewType = VK_IMAGE_VIEW_TYPE_2D_ARRAY,
   .format = VK_FORMAT_R8G8_UNORM,
   .components = { 0 },             // VK_COMPONENT_SWIZZLE_IDENTITY
   .subresourceRange = {
        .aspectMask = VK_IMAGE_ASPECT_COLOR_BIT,
        .baseMipLevel = 0,
        .levelCount = 1,
        .baseArrayLayer = 0,
        .layerCount = 2,
   }
};

vkCreateImageView(device, &viewCreateInfo, nullptr, &fdmImageView);

// Add fdmImage to render pass

VkAttachmentReference fragmentDensityMapAttachmentReference =
{
   fdmAttachmentIdx,
   VK_IMAGE_LAYOUT_FRAGMENT_DENSITY_MAP_OPTIMAL_EXT,
};

VkRenderPassFragmentDensityMapCreateInfoEXT fdmAttachmentCreateInfo =
{
   VK_STRUCTURE_TYPE_RENDER_PASS_FRAGMENT_DENSITY_MAP_CREATE_INFO_EXT,
   // ...
   fragmentDensityMapAttachmentReference,
};

VkRenderPassCreateInfo2 renderPassCreateInfo =
{
   VK_STRUCTURE_TYPE_RENDER_PASS_CREATE_INFO_2,
   &fdmAttachmentCreateInfo,
   // ...
};

vkCreateRenderPass2(device, &renderPassCreateInfo, nullptr, &renderPass);

// Add fdmImage to framebuffer
// Color and depth attachments can be created with
// VK_IMAGE_CREATE_SUBSAMPLED_BIT_EXT
VkFramebufferCreateInfo framebufferCreateInfo =
{
   .sType = VK_STRUCTURE_TYPE_FRAME_BUFFER_CREATE_INFO,
   // ...
   .renderPass = renderPass,
   // ...
   .pAttachments = pAttachments, // Includes fdmImageView at fdmAttachmentIdx
   .width = 1024,
   .height = 1024,
   .layers = 1
};

vkCreateFramebuffer(device, &framebufferCreateInfo, nullptr, &framebuffer);

// Start recording render pass in command buffer

VkRenderPassBeginInfo renderPassBeginInfo =
{
   .sType = VK_STRUCTURE_TYPE_RENDER_PASS_BEGIN_INFO,
   // ...
   .renderPass = renderPass,
   .framebuffer = framebuffer,
   // ...
};

// Can no longer modify the fdmImage's contents after this call
vkCmdBeginRenderPass2(commandBuffer, &renderPassBeginInfo, pSubpassBeginInfo);
```
