[**VK_VERSION_1_3**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html) — Vulkan version 1.3

## Description

Vulkan Version 1.3 [promoted](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-compatibility-promotion) a number of key extensions into the core API:

- [VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html)
- [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html)
- [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html)
- [VK\_KHR\_maintenance4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance4.html)
- [VK\_KHR\_shader\_integer\_dot\_product](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_integer_dot_product.html)
- [VK\_KHR\_shader\_non\_semantic\_info](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_non_semantic_info.html)
- [VK\_KHR\_shader\_terminate\_invocation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_terminate_invocation.html)
- [VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html)
- [VK\_KHR\_zero\_initialize\_workgroup\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_zero_initialize_workgroup_memory.html)
- [VK\_EXT\_4444\_formats](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_4444_formats.html)
- [VK\_EXT\_extended\_dynamic\_state](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state.html)
- [VK\_EXT\_extended\_dynamic\_state2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state2.html)
- [VK\_EXT\_image\_robustness](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_robustness.html)
- [VK\_EXT\_inline\_uniform\_block](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_inline_uniform_block.html)
- [VK\_EXT\_pipeline\_creation\_cache\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_creation_cache_control.html)
- [VK\_EXT\_pipeline\_creation\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_creation_feedback.html)
- [VK\_EXT\_private\_data](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_private_data.html)
- [VK\_EXT\_shader\_demote\_to\_helper\_invocation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_demote_to_helper_invocation.html)
- [VK\_EXT\_subgroup\_size\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_subgroup_size_control.html)
- [VK\_EXT\_texel\_buffer\_alignment](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_texel_buffer_alignment.html)
- [VK\_EXT\_texture\_compression\_astc\_hdr](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_texture_compression_astc_hdr.html)
- [VK\_EXT\_tooling\_info](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_tooling_info.html)
- [VK\_EXT\_ycbcr\_2plane\_444\_formats](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_ycbcr_2plane_444_formats.html)

All differences in behavior between these extensions and the corresponding Vulkan 1.3 functionality are summarized below.

Differences Relative to `VK_EXT_4444_formats`

If the `VK_EXT_4444_formats` extension is not supported, support for all formats defined by it are optional in Vulkan 1.3. There are no members in the [VkPhysicalDeviceVulkan13Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan13Features.html) structure corresponding to the `VkPhysicalDevice4444FormatsFeaturesEXT` structure.

Differences Relative to `VK_EXT_extended_dynamic_state`

All dynamic state enumerants and commands defined by `VK_EXT_extended_dynamic_state` are required in Vulkan 1.3. There are no members in the [VkPhysicalDeviceVulkan13Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan13Features.html) structure corresponding to the `VkPhysicalDeviceExtendedDynamicStateFeaturesEXT` structure.

Differences Relative to `VK_EXT_extended_dynamic_state2`

The optional dynamic state enumerants and commands defined by `VK_EXT_extended_dynamic_state2` for patch control points and logic op are not promoted in Vulkan 1.3. There are no members in the [VkPhysicalDeviceVulkan13Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan13Features.html) structure corresponding to the `VkPhysicalDeviceExtendedDynamicState2FeaturesEXT` structure.

Differences Relative to `VK_EXT_texel_buffer_alignment`

The more specific alignment requirements defined by [VkPhysicalDeviceTexelBufferAlignmentProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTexelBufferAlignmentProperties.html) are required in Vulkan 1.3. There are no members in the [VkPhysicalDeviceVulkan13Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan13Features.html) structure corresponding to the `VkPhysicalDeviceTexelBufferAlignmentFeaturesEXT` structure. The `texelBufferAlignment` feature is enabled if using a Vulkan 1.3 instance.

Differences Relative to `VK_EXT_texture_compression_astc_hdr`

If the `VK_EXT_texture_compression_astc_hdr` extension is not supported, support for all formats defined by it are optional in Vulkan 1.3. The [`textureCompressionASTC_HDR`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-textureCompressionASTC_HDR) member of [VkPhysicalDeviceVulkan13Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan13Features.html) indicates whether a Vulkan 1.3 implementation supports these formats.

Differences Relative to `VK_EXT_ycbcr_2plane_444_formats`

If the `VK_EXT_ycbcr_2plane_444_formats` extension is not supported, support for all formats defined by it are optional in Vulkan 1.3. There are no members in the [VkPhysicalDeviceVulkan13Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan13Features.html) structure corresponding to the `VkPhysicalDeviceYcbcr2Plane444FormatsFeaturesEXT` structure.

Additional Vulkan 1.3 Feature Support

In addition to the promoted extensions described above, Vulkan 1.3 added required support for:

- SPIR-V version 1.6

  - SPIR-V 1.6 deprecates (but does not remove) the `WorkgroupSize` decoration.
- The [`bufferDeviceAddress`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddress) feature which indicates support for accessing memory in shaders as storage buffers via [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html).
- The [`vulkanMemoryModel`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-vulkanMemoryModel) and [`vulkanMemoryModelDeviceScope`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-vulkanMemoryModelDeviceScope) features, which indicate support for the corresponding Vulkan Memory Model capabilities.
- The [`maxInlineUniformTotalSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxInlineUniformTotalSize) limit is added to provide the total size of all inline uniform block bindings in a pipeline layout.

### New Macros

- [VK\_API\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_3.html)

### New Base Types

- [VkFlags64](https://docs.vulkan.org/refpages/latest/refpages/source/VkFlags64.html)

### New Object Types

- [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html)

### New Commands

- [vkCmdBeginRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html)
- [vkCmdBindVertexBuffers2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers2.html)
- [vkCmdBlitImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage2.html)
- [vkCmdCopyBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBuffer2.html)
- [vkCmdCopyBufferToImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBufferToImage2.html)
- [vkCmdCopyImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage2.html)
- [vkCmdCopyImageToBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer2.html)
- [vkCmdEndRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering.html)
- [vkCmdPipelineBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPipelineBarrier2.html)
- [vkCmdResetEvent2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResetEvent2.html)
- [vkCmdResolveImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage2.html)
- [vkCmdSetCullMode](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetCullMode.html)
- [vkCmdSetDepthBiasEnable](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthBiasEnable.html)
- [vkCmdSetDepthBoundsTestEnable](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthBoundsTestEnable.html)
- [vkCmdSetDepthCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthCompareOp.html)
- [vkCmdSetDepthTestEnable](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthTestEnable.html)
- [vkCmdSetDepthWriteEnable](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDepthWriteEnable.html)
- [vkCmdSetEvent2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetEvent2.html)
- [vkCmdSetFrontFace](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetFrontFace.html)
- [vkCmdSetPrimitiveRestartEnable](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPrimitiveRestartEnable.html)
- [vkCmdSetPrimitiveTopology](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetPrimitiveTopology.html)
- [vkCmdSetRasterizerDiscardEnable](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetRasterizerDiscardEnable.html)
- [vkCmdSetScissorWithCount](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetScissorWithCount.html)
- [vkCmdSetStencilOp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilOp.html)
- [vkCmdSetStencilTestEnable](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetStencilTestEnable.html)
- [vkCmdSetViewportWithCount](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetViewportWithCount.html)
- [vkCmdWaitEvents2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWaitEvents2.html)
- [vkCmdWriteTimestamp2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp2.html)
- [vkCreatePrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePrivateDataSlot.html)
- [vkDestroyPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyPrivateDataSlot.html)
- [vkGetDeviceBufferMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceBufferMemoryRequirements.html)
- [vkGetDeviceImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageMemoryRequirements.html)
- [vkGetDeviceImageSparseMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceImageSparseMemoryRequirements.html)
- [vkGetPhysicalDeviceToolProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceToolProperties.html)
- [vkGetPrivateData](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPrivateData.html)
- [vkQueueSubmit2](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSubmit2.html)
- [vkSetPrivateData](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetPrivateData.html)

### New Structures

- [VkBlitImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageInfo2.html)
- [VkBufferCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCopy2.html)
- [VkBufferImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferImageCopy2.html)
- [VkBufferMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier2.html)
- [VkCommandBufferSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferSubmitInfo.html)
- [VkCopyBufferInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferInfo2.html)
- [VkCopyBufferToImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferToImageInfo2.html)
- [VkCopyImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageInfo2.html)
- [VkCopyImageToBufferInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToBufferInfo2.html)
- [VkDependencyInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyInfo.html)
- [VkDeviceBufferMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceBufferMemoryRequirements.html)
- [VkDeviceImageMemoryRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceImageMemoryRequirements.html)
- [VkImageBlit2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit2.html)
- [VkImageCopy2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCopy2.html)
- [VkImageMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier2.html)
- [VkImageResolve2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageResolve2.html)
- [VkPhysicalDeviceToolProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceToolProperties.html)
- [VkPipelineCreationFeedback](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedback.html)
- [VkPrivateDataSlotCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateInfo.html)
- [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html)
- [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html)
- [VkResolveImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageInfo2.html)
- [VkSemaphoreSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSubmitInfo.html)
- [VkSubmitInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo2.html)
- Extending [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html):

  - [VkCommandBufferInheritanceRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceRenderingInfo.html)
- Extending [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html):

  - [VkDescriptorPoolInlineUniformBlockCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolInlineUniformBlockCreateInfo.html)
- Extending [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkDevicePrivateDataCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevicePrivateDataCreateInfo.html)
- Extending [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html):

  - [VkFormatProperties3](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties3.html)
- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html):

  - [VkPipelineRenderingCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRenderingCreateInfo.html)
- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkComputePipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineCreateInfo.html), [VkRayTracingPipelineCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoNV.html), [VkRayTracingPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoKHR.html), [VkExecutionGraphPipelineCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineCreateInfoAMDX.html), [VkDataGraphPipelineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineCreateInfoARM.html):

  - [VkPipelineCreationFeedbackCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedbackCreateInfo.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDynamicRenderingFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDynamicRenderingFeatures.html)
  - [VkPhysicalDeviceImageRobustnessFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageRobustnessFeatures.html)
  - [VkPhysicalDeviceInlineUniformBlockFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceInlineUniformBlockFeatures.html)
  - [VkPhysicalDeviceMaintenance4Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance4Features.html)
  - [VkPhysicalDevicePipelineCreationCacheControlFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineCreationCacheControlFeatures.html)
  - [VkPhysicalDevicePrivateDataFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePrivateDataFeatures.html)
  - [VkPhysicalDeviceShaderDemoteToHelperInvocationFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderDemoteToHelperInvocationFeatures.html)
  - [VkPhysicalDeviceShaderIntegerDotProductFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderIntegerDotProductFeatures.html)
  - [VkPhysicalDeviceShaderTerminateInvocationFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderTerminateInvocationFeatures.html)
  - [VkPhysicalDeviceSubgroupSizeControlFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupSizeControlFeatures.html)
  - [VkPhysicalDeviceSynchronization2Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSynchronization2Features.html)
  - [VkPhysicalDeviceTextureCompressionASTCHDRFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTextureCompressionASTCHDRFeatures.html)
  - [VkPhysicalDeviceVulkan13Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan13Features.html)
  - [VkPhysicalDeviceZeroInitializeWorkgroupMemoryFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceZeroInitializeWorkgroupMemoryFeatures.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceInlineUniformBlockProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceInlineUniformBlockProperties.html)
  - [VkPhysicalDeviceMaintenance4Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance4Properties.html)
  - [VkPhysicalDeviceShaderIntegerDotProductProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderIntegerDotProductProperties.html)
  - [VkPhysicalDeviceSubgroupSizeControlProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupSizeControlProperties.html)
  - [VkPhysicalDeviceTexelBufferAlignmentProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTexelBufferAlignmentProperties.html)
  - [VkPhysicalDeviceVulkan13Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan13Properties.html)
- Extending [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html), [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html):

  - [VkPipelineShaderStageRequiredSubgroupSizeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageRequiredSubgroupSizeCreateInfo.html)
- Extending [VkSubpassDependency2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDependency2.html):

  - [VkMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrier2.html)
- Extending [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html):

  - [VkWriteDescriptorSetInlineUniformBlock](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetInlineUniformBlock.html)

### New Enums

- [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html)
- [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html)
- [VkPipelineCreationFeedbackFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedbackFlagBits.html)
- [VkPipelineStageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2.html)
- [VkPrivateDataSlotCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBits.html)
- [VkRenderingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBits.html)
- [VkSubmitFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitFlagBits.html)
- [VkToolPurposeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlagBits.html)

### New Bitmasks

- [VkAccessFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags2.html)
- [VkFormatFeatureFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags2.html)
- [VkPipelineCreationFeedbackFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreationFeedbackFlags.html)
- [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html)
- [VkPrivateDataSlotCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlags.html)
- [VkRenderingFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlags.html)
- [VkSubmitFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitFlags.html)
- [VkToolPurposeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkToolPurposeFlags.html)

### New Enum Constants

- Extending [VkAccessFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html):

  - [VK\_ACCESS\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html)
- Extending [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html):

  - [VK\_ATTACHMENT\_STORE\_OP\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html)
- Extending [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html):

  - [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_CULL\_MODE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_BIAS\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_BOUNDS\_TEST\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_COMPARE\_OP](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_TEST\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_DEPTH\_WRITE\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_FRONT\_FACE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_PRIMITIVE\_RESTART\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_PRIMITIVE\_TOPOLOGY](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_RASTERIZER\_DISCARD\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_SCISSOR\_WITH\_COUNT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_STENCIL\_OP](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_STENCIL\_TEST\_ENABLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_VERTEX\_INPUT\_BINDING\_STRIDE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_VIEWPORT\_WITH\_COUNT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkEventCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlagBits.html):

  - [VK\_EVENT\_CREATE\_DEVICE\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlagBits.html)
- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_A4B4G4R4\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_A4R4G4B4\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x10\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x5\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x6\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x8\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_12x10\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_12x12\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x4\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x4\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x5\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x5\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x6\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_8x5\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_8x6\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_8x8\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6R10X6\_2PLANE\_444\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4R12X4\_2PLANE\_444\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16R16\_2PLANE\_444\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8R8\_2PLANE\_444\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_SAMPLED\_IMAGE\_FILTER\_CUBIC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
- Extending [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html):

  - [VK\_IMAGE\_ASPECT\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_PRIVATE\_DATA\_SLOT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkPipelineCacheCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html):

  - [VK\_PIPELINE\_CACHE\_CREATE\_EXTERNALLY\_SYNCHRONIZED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheCreateFlagBits.html)
- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_EARLY\_RETURN\_ON\_FAILURE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
  - [VK\_PIPELINE\_CREATE\_FAIL\_ON\_PIPELINE\_COMPILE\_REQUIRED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkPipelineShaderStageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateFlagBits.html):

  - [VK\_PIPELINE\_SHADER\_STAGE\_CREATE\_ALLOW\_VARYING\_SUBGROUP\_SIZE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateFlagBits.html)
  - [VK\_PIPELINE\_SHADER\_STAGE\_CREATE\_REQUIRE\_FULL\_SUBGROUPS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateFlagBits.html)
- Extending [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html):

  - [VK\_PIPELINE\_STAGE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_PIPELINE\_COMPILE\_REQUIRED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BLIT\_IMAGE\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BUFFER\_COPY\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BUFFER\_IMAGE\_COPY\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BUFFER\_MEMORY\_BARRIER\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COMMAND\_BUFFER\_INHERITANCE\_RENDERING\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COMMAND\_BUFFER\_SUBMIT\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_BUFFER\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_BUFFER\_TO\_IMAGE\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_IMAGE\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_IMAGE\_TO\_BUFFER\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEPENDENCY\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_POOL\_INLINE\_UNIFORM\_BLOCK\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_BUFFER\_MEMORY\_REQUIREMENTS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_IMAGE\_MEMORY\_REQUIREMENTS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_PRIVATE\_DATA\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_FORMAT\_PROPERTIES\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_BLIT\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_COPY\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_MEMORY\_BARRIER\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_RESOLVE\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_BARRIER\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DYNAMIC\_RENDERING\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_ROBUSTNESS\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_INLINE\_UNIFORM\_BLOCK\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_INLINE\_UNIFORM\_BLOCK\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_4\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_4\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PIPELINE\_CREATION\_CACHE\_CONTROL\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PRIVATE\_DATA\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_DEMOTE\_TO\_HELPER\_INVOCATION\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_INTEGER\_DOT\_PRODUCT\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_INTEGER\_DOT\_PRODUCT\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_TERMINATE\_INVOCATION\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SUBGROUP\_SIZE\_CONTROL\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SUBGROUP\_SIZE\_CONTROL\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SYNCHRONIZATION\_2\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TEXEL\_BUFFER\_ALIGNMENT\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TEXTURE\_COMPRESSION\_ASTC\_HDR\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TOOL\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_1\_3\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_1\_3\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_ZERO\_INITIALIZE\_WORKGROUP\_MEMORY\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_CREATION\_FEEDBACK\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_RENDERING\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_SHADER\_STAGE\_REQUIRED\_SUBGROUP\_SIZE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PRIVATE\_DATA\_SLOT\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_ATTACHMENT\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RESOLVE\_IMAGE\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SEMAPHORE\_SUBMIT\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBMIT\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_WRITE\_DESCRIPTOR\_SET\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html)
