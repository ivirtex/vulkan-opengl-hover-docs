[**VK_VERSION_1_4**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html) — Vulkan version 1.4

## Description

Vulkan Version 1.4 [promoted](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-compatibility-promotion) a number of key extensions into the core API:

- [VK\_KHR\_dynamic\_rendering\_local\_read](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering_local_read.html)
- [VK\_KHR\_global\_priority](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_global_priority.html)
- [VK\_KHR\_index\_type\_uint8](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_index_type_uint8.html)
- [VK\_KHR\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_line_rasterization.html)
- [VK\_KHR\_load\_store\_op\_none](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_load_store_op_none.html)
- [VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html)
- [VK\_KHR\_maintenance6](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance6.html)
- [VK\_KHR\_map\_memory2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_map_memory2.html)
- [VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html)
- [VK\_KHR\_shader\_expect\_assume](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_expect_assume.html)
- [VK\_KHR\_shader\_float\_controls2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_float_controls2.html)
- [VK\_KHR\_shader\_subgroup\_rotate](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_subgroup_rotate.html)
- [VK\_KHR\_vertex\_attribute\_divisor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_vertex_attribute_divisor.html)
- [VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html)
- [VK\_EXT\_pipeline\_protected\_access](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_protected_access.html)
- [VK\_EXT\_pipeline\_robustness](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_robustness.html)

All differences in behavior between these extensions and the corresponding Vulkan 1.4 functionality are summarized below.

Differences Relative to `VK_KHR_dynamic_rendering_local_read`

If the [VK\_KHR\_dynamic\_rendering\_local\_read](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering_local_read.html) extension is not supported, Vulkan 1.4 implementations **must** support local read only for storage resources and single sampled color attachments.

Support for reading depth/stencil attachments and multi-sampled attachments are respectively gated behind the new boolean `dynamicRenderingLocalReadDepthStencilAttachments` and `dynamicRenderingLocalReadMultisampledAttachments` properties.

- If `dynamicRenderingLocalReadDepthStencilAttachments` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), implementations do not support depth/stencil attachment access within dynamic rendering.
- If `dynamicRenderingLocalReadMultisampledAttachments` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), implementations do not support multisampled attachment access within dynamic rendering.
- If both properties are [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the full functionality of the extension is supported.

Differences Relative to `VK_EXT_host_image_copy`

If the [VK\_EXT\_host\_image\_copy](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html) extension is not supported, support for it is optional in Vulkan 1.4.

- An implementation that has a [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) queue must support either:

  - the [`hostImageCopy`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-hostImageCopy) feature; or
  - an additional queue that supports [VK\_QUEUE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).

Differences Relative to `VK_KHR_push_descriptor`

[VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html) did not include a feature bit, so a new feature bit has been added to [VkPhysicalDeviceVulkan14Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan14Features.html) to gate its functionality: [`pushDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-pushDescriptor). Enabling this new feature has the same effect as enabling the extension.

Differences Relative to `VK_EXT_pipeline_protected_access`

[VK\_EXT\_pipeline\_protected\_access](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_protected_access.html) is only useful when the [`protectedMemory`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-protectedMemory) feature is supported. As the [`protectedMemory`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-protectedMemory) feature is optional in core Vulkan, the [`pipelineProtectedAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-pipelineProtectedAccess) feature is only required when the [`protectedMemory`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-protectedMemory) feature is supported.

Differences Relative to `VK_KHR_line_rasterization`

The [`bresenhamLines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bresenhamLines) feature is required, rather than just any one of the line style features.

Differences Relative to `VK_KHR_shader_subgroup_rotate`

The [`shaderSubgroupRotateClustered`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderSubgroupRotateClustered) feature is required in addition to [`shaderSubgroupRotate`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderSubgroupRotate).

Additional Vulkan 1.4 Feature Support

In addition to the promoted extensions described above, Vulkan 1.4 added required support for:

- All queues supporting [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) or [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) **must** also advertise [VK\_QUEUE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).
- Clustered subgroup operations **must** be advertised in Vulkan 1.4 via setting both [VK\_SUBGROUP\_FEATURE\_CLUSTERED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) and [VK\_SUBGROUP\_FEATURE\_ROTATE\_CLUSTERED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) (as an interaction with the promoted [VK\_KHR\_shader\_subgroup\_rotate](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_subgroup_rotate.html) functionality) in [`supportedOperations`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-subgroupSupportedOperations).
- The following features that were optional in earlier versions:

  - [`fullDrawIndexUint32`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-fullDrawIndexUint32)
  - [`imageCubeArray`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-imageCubeArray)
  - [`independentBlend`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-independentBlend)
  - [`sampleRateShading`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-sampleRateShading)
  - [`drawIndirectFirstInstance`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-drawIndirectFirstInstance)
  - [`depthClamp`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-depthClamp)
  - [`depthBiasClamp`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-depthBiasClamp)
  - [`samplerAnisotropy`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-samplerAnisotropy)
  - [`fragmentStoresAndAtomics`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-fragmentStoresAndAtomics)
  - [`shaderStorageImageExtendedFormats`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderStorageImageExtendedFormats)
  - [`shaderUniformBufferArrayDynamicIndexing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderUniformBufferArrayDynamicIndexing)
  - [`shaderSampledImageArrayDynamicIndexing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderSampledImageArrayDynamicIndexing)
  - [`shaderStorageBufferArrayDynamicIndexing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderStorageBufferArrayDynamicIndexing)
  - [`shaderStorageImageArrayDynamicIndexing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderStorageImageArrayDynamicIndexing)
  - [`shaderImageGatherExtended`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderImageGatherExtended)
  - [`shaderInt16`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderInt16)
  - [`largePoints`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-largePoints)
  - [`samplerYcbcrConversion`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-samplerYcbcrConversion)
  - [`storageBuffer16BitAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-storageBuffer16BitAccess)
  - [`variablePointers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-variablePointers)
  - [`variablePointersStorageBuffer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-variablePointersStorageBuffer)
  - [`samplerMirrorClampToEdge`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-samplerMirrorClampToEdge)
  - [`scalarBlockLayout`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-scalarBlockLayout)
  - [`shaderUniformTexelBufferArrayDynamicIndexing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderUniformTexelBufferArrayDynamicIndexing)
  - [`shaderStorageTexelBufferArrayDynamicIndexing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderStorageTexelBufferArrayDynamicIndexing)
  - [`shaderInt8`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderInt8)
  - [`storageBuffer8BitAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-storageBuffer8BitAccess)

Updated Vulkan 1.4 Limit Support

Vulkan 1.4 also requires support for the following updated limits:

- [`maxImageDimension1D`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxImageDimension1D) is increased from 4096 to 8192
- [`maxImageDimension2D`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxImageDimension2D) is increased from 4096 to 8192
- [`maxImageDimension3D`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxImageDimension3D) is increased from 256 to 512
- [`maxImageDimensionCube`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxImageDimensionCube) is increased from 4096 to 8192
- [`maxImageArrayLayers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxImageArrayLayers) is increased from 256 to 2048
- [`maxUniformBufferRange`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxUniformBufferRange) is increased from 16384 to 65536
- [`maxPushConstantsSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxPushConstantsSize) is increased from 128 to 256
- [`bufferImageGranularity`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-bufferImageGranularity) is decreased from 131072 to 4096
- [`maxBoundDescriptorSets`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxBoundDescriptorSets) is increased from 4 to 7
- [`maxPerStageDescriptorUniformBuffers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxPerStageDescriptorUniformBuffers) is increased from 12 to 15
- [`maxPerStageResources`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxPerStageResources) is increased from 128 to 200
- [`maxDescriptorSetUniformBuffers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxDescriptorSetUniformBuffers) is increased from 72 to 90
- [`maxDescriptorSetStorageBuffers`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxDescriptorSetStorageBuffers) is increased from 24 to 96
- [`maxDescriptorSetStorageImages`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxDescriptorSetStorageImages) is increased from 24 to 144
- [`maxFragmentCombinedOutputResources`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxFragmentCombinedOutputResources) is increased from 4 to 16
- [`maxComputeWorkGroupInvocations`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxComputeWorkGroupInvocations) is increased from 128 to 256
- [`maxComputeWorkGroupSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxComputeWorkGroupSize) is increased from (128,128,64) to (256,256,64)
- [`shaderSignedZeroInfNanPreserveFloat16`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-shaderSignedZeroInfNanPreserveFloat16) is changed from unspecified to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- [`shaderSignedZeroInfNanPreserveFloat32`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-shaderSignedZeroInfNanPreserveFloat32) is changed from unspecified to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- [`subTexelPrecisionBits`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-subTexelPrecisionBits) is increased from 4 to 8
- [`mipmapPrecisionBits`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-mipmapPrecisionBits) is increased from 4 to 6
- [`maxSamplerLodBias`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxSamplerLodBias) is increased from 2 to 14
- [`maxViewportDimensions`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxViewportDimensions) is increased from (4096,4096) to (7680,7680)
- [`viewportBoundsRange`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-viewportboundsrange) is increased from (-8192,8191) to (-15360,15359)
- [`maxFramebufferWidth`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxFramebufferWidth) is increased from 4096 to 7680
- [`maxFramebufferHeight`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxFramebufferHeight) is increased from 4096 to 7680
- [`maxColorAttachments`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxColorAttachments) is increased from 7 to 8
- [`timestampComputeAndGraphics`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-timestampComputeAndGraphics) is changed from unspecified to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- [`pointSizeRange`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-pointSizeRange) is increased from (1.0,64.0 - ULP) to (1.0,256.0 - `pointSizeGranularity`)
- [`pointSizeGranularity`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-pointSizeGranularity) is decreased from 1.0 to 0.125
- [`lineWidthGranularity`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-lineWidthGranularity) is decreased from 1.0 to 0.5
- [`standardSampleLocations`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-standardSampleLocations) is changed from unspecified to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)

### New Macros

- [VK\_API\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_4.html)

### New Commands

- [vkCmdBindDescriptorSets2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindDescriptorSets2.html)
- [vkCmdBindIndexBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer2.html)
- [vkCmdPushConstants2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushConstants2.html)
- [vkCmdPushDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSet.html)
- [vkCmdPushDescriptorSet2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSet2.html)
- [vkCmdPushDescriptorSetWithTemplate](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSetWithTemplate.html)
- [vkCmdPushDescriptorSetWithTemplate2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSetWithTemplate2.html)
- [vkCmdSetLineStipple](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLineStipple.html)
- [vkCmdSetRenderingAttachmentLocations](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetRenderingAttachmentLocations.html)
- [vkCmdSetRenderingInputAttachmentIndices](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetRenderingInputAttachmentIndices.html)
- [vkCopyImageToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToImage.html)
- [vkCopyImageToMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToMemory.html)
- [vkCopyMemoryToImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToImage.html)
- [vkGetDeviceImageSubresourceLayout](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageSubresourceLayout.html)
- [vkGetImageSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2.html)
- [vkGetRenderingAreaGranularity](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRenderingAreaGranularity.html)
- [vkMapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkMapMemory2.html)
- [vkTransitionImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/vkTransitionImageLayout.html)
- [vkUnmapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory2.html)

### New Structures

- [VkBindDescriptorSetsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDescriptorSetsInfo.html)
- [VkCopyImageToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToImageInfo.html)
- [VkCopyImageToMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToMemoryInfo.html)
- [VkCopyMemoryToImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfo.html)
- [VkDeviceImageSubresourceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceImageSubresourceInfo.html)
- [VkHostImageLayoutTransitionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageLayoutTransitionInfo.html)
- [VkImageSubresource2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource2.html)
- [VkImageToMemoryCopy](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageToMemoryCopy.html)
- [VkMemoryMapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryMapInfo.html)
- [VkMemoryToImageCopy](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryToImageCopy.html)
- [VkMemoryUnmapInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapInfo.html)
- [VkPushConstantsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantsInfo.html)
- [VkPushDescriptorSetInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDescriptorSetInfo.html)
- [VkPushDescriptorSetWithTemplateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDescriptorSetWithTemplateInfo.html)
- [VkRenderingAreaInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAreaInfo.html)
- [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html)
- [VkVertexInputBindingDivisorDescription](https://docs.vulkan.org/refpages/latest/refpages/source/VkVertexInputBindingDivisorDescription.html)
- Extending [VkBindBufferMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryInfo.html), [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html):

  - [VkBindMemoryStatus](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindMemoryStatus.html)
- Extending [VkBufferViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferViewCreateInfo.html), [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html), [VkPhysicalDeviceExternalBufferInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalBufferInfo.html), [VkDescriptorBufferBindingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBufferBindingInfoEXT.html):

  - [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html)
- Extending [VkComputePipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineCreateInfo.html), [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html), [VkRayTracingPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoKHR.html):

  - [VkPipelineCreateFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags2CreateInfo.html)
- Extending [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html):

  - [VkDeviceQueueGlobalPriorityCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueGlobalPriorityCreateInfo.html)
- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html):

  - [VkRenderingAttachmentLocationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentLocationInfo.html)
  - [VkRenderingInputAttachmentIndexInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInputAttachmentIndexInfo.html)
- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkComputePipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineCreateInfo.html), [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html), [VkRayTracingPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoKHR.html):

  - [VkPipelineRobustnessCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessCreateInfo.html)
- Extending [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html):

  - [VkHostImageCopyDevicePerformanceQuery](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyDevicePerformanceQuery.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDynamicRenderingLocalReadFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDynamicRenderingLocalReadFeatures.html)
  - [VkPhysicalDeviceGlobalPriorityQueryFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGlobalPriorityQueryFeatures.html)
  - [VkPhysicalDeviceHostImageCopyFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHostImageCopyFeatures.html)
  - [VkPhysicalDeviceIndexTypeUint8Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIndexTypeUint8Features.html)
  - [VkPhysicalDeviceLineRasterizationFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLineRasterizationFeatures.html)
  - [VkPhysicalDeviceMaintenance5Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance5Features.html)
  - [VkPhysicalDeviceMaintenance6Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6Features.html)
  - [VkPhysicalDevicePipelineProtectedAccessFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineProtectedAccessFeatures.html)
  - [VkPhysicalDevicePipelineRobustnessFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineRobustnessFeatures.html)
  - [VkPhysicalDeviceShaderExpectAssumeFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderExpectAssumeFeatures.html)
  - [VkPhysicalDeviceShaderFloatControls2Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderFloatControls2Features.html)
  - [VkPhysicalDeviceShaderSubgroupRotateFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderSubgroupRotateFeatures.html)
  - [VkPhysicalDeviceVertexAttributeDivisorFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAttributeDivisorFeatures.html)
  - [VkPhysicalDeviceVulkan14Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan14Features.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceHostImageCopyProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHostImageCopyProperties.html)
  - [VkPhysicalDeviceLineRasterizationProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLineRasterizationProperties.html)
  - [VkPhysicalDeviceMaintenance5Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance5Properties.html)
  - [VkPhysicalDeviceMaintenance6Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6Properties.html)
  - [VkPhysicalDevicePipelineRobustnessProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineRobustnessProperties.html)
  - [VkPhysicalDevicePushDescriptorProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushDescriptorProperties.html)
  - [VkPhysicalDeviceVertexAttributeDivisorProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVertexAttributeDivisorProperties.html)
  - [VkPhysicalDeviceVulkan14Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan14Properties.html)
- Extending [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html):

  - [VkPipelineRasterizationLineStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationLineStateCreateInfo.html)
- Extending [VkPipelineVertexInputStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputStateCreateInfo.html):

  - [VkPipelineVertexInputDivisorStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineVertexInputDivisorStateCreateInfo.html)
- Extending [VkQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyProperties2.html):

  - [VkQueueFamilyGlobalPriorityProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyGlobalPriorityProperties.html)
- Extending [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html):

  - [VkSubresourceHostMemcpySize](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceHostMemcpySize.html)

### New Enums

- [VkBufferUsageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html)
- [VkHostImageCopyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBits.html)
- [VkLineRasterizationMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationMode.html)
- [VkMemoryUnmapFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlagBits.html)
- [VkPipelineCreateFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html)
- [VkPipelineRobustnessBufferBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehavior.html)
- [VkPipelineRobustnessImageBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehavior.html)
- [VkQueueGlobalPriority](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html)

### New Bitmasks

- [VkBufferUsageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2.html)
- [VkHostImageCopyFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlags.html)
- [VkMemoryUnmapFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryUnmapFlags.html)
- [VkPipelineCreateFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags2.html)

### New Enum Constants

- [VK\_MAX\_GLOBAL\_PRIORITY\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_GLOBAL_PRIORITY_SIZE.html)
- Extending [VkAttachmentLoadOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html):

  - [VK\_ATTACHMENT\_LOAD\_OP\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html)
- Extending [VkBufferUsageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html):

  - [VK\_BUFFER\_USAGE\_2\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- Extending [VkDescriptorSetLayoutCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html):

  - [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_PUSH\_DESCRIPTOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html)
- Extending [VkDescriptorUpdateTemplateType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateType.html):

  - [VK\_DESCRIPTOR\_UPDATE\_TEMPLATE\_TYPE\_PUSH\_DESCRIPTORS](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateTypeKHR.html)
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_LINE\_STIPPLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_A1B5G5R5\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_A8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_HOST\_IMAGE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_RENDERING\_LOCAL\_READ](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html):

  - [VK\_IMAGE\_USAGE\_HOST\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- Extending [VkIndexType](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html):

  - [VK\_INDEX\_TYPE\_UINT8](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndexType.html)
- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_NO\_PROTECTED\_ACCESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
  - [VK\_PIPELINE\_CREATE\_PROTECTED\_ACCESS\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_NOT\_PERMITTED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_DESCRIPTOR\_SETS\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_MEMORY\_STATUS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BUFFER\_USAGE\_FLAGS\_2\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_IMAGE\_TO\_IMAGE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_IMAGE\_TO\_MEMORY\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_MEMORY\_TO\_IMAGE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_IMAGE\_SUBRESOURCE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_QUEUE\_GLOBAL\_PRIORITY\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_HOST\_IMAGE\_COPY\_DEVICE\_PERFORMANCE\_QUERY](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_HOST\_IMAGE\_LAYOUT\_TRANSITION\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_SUBRESOURCE\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_TO\_MEMORY\_COPY](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_MAP\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_TO\_IMAGE\_COPY](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_UNMAP\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DYNAMIC\_RENDERING\_LOCAL\_READ\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_GLOBAL\_PRIORITY\_QUERY\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_HOST\_IMAGE\_COPY\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_HOST\_IMAGE\_COPY\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_INDEX\_TYPE\_UINT8\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_LINE\_RASTERIZATION\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_LINE\_RASTERIZATION\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_5\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_5\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_6\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_6\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PIPELINE\_PROTECTED\_ACCESS\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PIPELINE\_ROBUSTNESS\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PIPELINE\_ROBUSTNESS\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PUSH\_DESCRIPTOR\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_EXPECT\_ASSUME\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_FLOAT\_CONTROLS\_2\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_SUBGROUP\_ROTATE\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VERTEX\_ATTRIBUTE\_DIVISOR\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VERTEX\_ATTRIBUTE\_DIVISOR\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_1\_4\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_1\_4\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_CREATE\_FLAGS\_2\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_RASTERIZATION\_LINE\_STATE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_ROBUSTNESS\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_VERTEX\_INPUT\_DIVISOR\_STATE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PUSH\_CONSTANTS\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PUSH\_DESCRIPTOR\_SET\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PUSH\_DESCRIPTOR\_SET\_WITH\_TEMPLATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUEUE\_FAMILY\_GLOBAL\_PRIORITY\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_AREA\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_ATTACHMENT\_LOCATION\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_INPUT\_ATTACHMENT\_INDEX\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBRESOURCE\_HOST\_MEMCPY\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBRESOURCE\_LAYOUT\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSubgroupFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html):

  - [VK\_SUBGROUP\_FEATURE\_ROTATE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html)
  - [VK\_SUBGROUP\_FEATURE\_ROTATE\_CLUSTERED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html)
