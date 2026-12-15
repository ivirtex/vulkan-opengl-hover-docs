[**VK_VERSION_1_2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html) — Vulkan version 1.2

## Description

Vulkan Version 1.2 [promoted](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-compatibility-promotion) a number of key extensions into the core API:

- [VK\_KHR\_8bit\_storage](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_8bit_storage.html)
- [VK\_KHR\_buffer\_device\_address](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_buffer_device_address.html)
- [VK\_KHR\_create\_renderpass2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_create_renderpass2.html)
- [VK\_KHR\_depth\_stencil\_resolve](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_depth_stencil_resolve.html)
- [VK\_KHR\_draw\_indirect\_count](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_draw_indirect_count.html)
- [VK\_KHR\_driver\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_driver_properties.html)
- [VK\_KHR\_image\_format\_list](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_image_format_list.html)
- [VK\_KHR\_imageless\_framebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_imageless_framebuffer.html)
- [VK\_KHR\_sampler\_mirror\_clamp\_to\_edge](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_sampler_mirror_clamp_to_edge.html)
- [VK\_KHR\_separate\_depth\_stencil\_layouts](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_separate_depth_stencil_layouts.html)
- [VK\_KHR\_shader\_atomic\_int64](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_atomic_int64.html)
- [VK\_KHR\_shader\_float16\_int8](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_float16_int8.html)
- [VK\_KHR\_shader\_float\_controls](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_float_controls.html)
- [VK\_KHR\_shader\_subgroup\_extended\_types](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_subgroup_extended_types.html)
- [VK\_KHR\_spirv\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_spirv_1_4.html)
- [VK\_KHR\_timeline\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_timeline_semaphore.html)
- [VK\_KHR\_uniform\_buffer\_standard\_layout](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_uniform_buffer_standard_layout.html)
- [VK\_KHR\_vulkan\_memory\_model](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_vulkan_memory_model.html)
- [VK\_EXT\_descriptor\_indexing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_indexing.html)
- [VK\_EXT\_host\_query\_reset](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_query_reset.html)
- [VK\_EXT\_sampler\_filter\_minmax](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sampler_filter_minmax.html)
- [VK\_EXT\_scalar\_block\_layout](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_scalar_block_layout.html)
- [VK\_EXT\_separate\_stencil\_usage](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_separate_stencil_usage.html)
- [VK\_EXT\_shader\_viewport\_index\_layer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_viewport_index_layer.html)

All differences in behavior between these extensions and the corresponding Vulkan 1.2 functionality are summarized below.

Differences Relative to `VK_KHR_8bit_storage`

If the `VK_KHR_8bit_storage` extension is not supported, support for the SPIR-V [`storageBuffer8BitAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-storageBuffer8BitAccess) capability in shader modules is optional. Support for this feature is defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`storageBuffer8BitAccess` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_KHR_draw_indirect_count`

If the `VK_KHR_draw_indirect_count` extension is not supported, support for the commands [vkCmdDrawIndirectCount](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirectCount.html) and [vkCmdDrawIndexedIndirectCount](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirectCount.html) is optional. Support for this feature is defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`drawIndirectCount` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_KHR_sampler_mirror_clamp_to_edge`

If the `VK_KHR_sampler_mirror_clamp_to_edge` extension is not supported, support for the [VkSamplerAddressMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) [VK\_SAMPLER\_ADDRESS\_MODE\_MIRROR\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) is optional. Support for this feature is defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`samplerMirrorClampToEdge` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_EXT_descriptor_indexing`

If the `VK_EXT_descriptor_indexing` extension is not supported, support for the [`descriptorIndexing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorIndexing) feature is optional. Support for this feature is defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`descriptorIndexing` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_EXT_scalar_block_layout`

If the `VK_EXT_scalar_block_layout` extension is not supported, support for the [`scalarBlockLayout`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-scalarBlockLayout) feature is optional. Support for this feature is defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`scalarBlockLayout` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_EXT_shader_viewport_index_layer`

The `ShaderViewportIndexLayerEXT` SPIR-V capability was replaced with the `ShaderViewportIndex` and `ShaderLayer` capabilities. Declaring both is equivalent to declaring `ShaderViewportIndexLayerEXT`. If the `VK_EXT_shader_viewport_index_layer` extension is not supported, support for the `ShaderViewportIndexLayerEXT` SPIR-V capability is optional. Support for this feature is defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`shaderOutputViewportIndex` and [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`shaderOutputLayer` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_KHR_buffer_device_address`

If the `VK_KHR_buffer_device_address` extension is not supported, support for the [`bufferDeviceAddress`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bufferDeviceAddress) feature is optional. Support for this feature is defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`bufferDeviceAddress` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_KHR_shader_atomic_int64`

If the `VK_KHR_shader_atomic_int64` extension is not supported, support for the [`shaderBufferInt64Atomics`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderBufferInt64Atomics) feature is optional. Support for this feature is defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`shaderBufferInt64Atomics` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_KHR_shader_float16_int8`

If the `VK_KHR_shader_float16_int8` extension is not supported, support for the [`shaderFloat16`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderFloat16) and [`shaderInt8`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderInt8) features is optional. Support for these features are defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`shaderFloat16` and [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`shaderInt8` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_KHR_vulkan_memory_model`

If the `VK_KHR_vulkan_memory_model` extension is not supported, support for the [`vulkanMemoryModel`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-vulkanMemoryModel) feature is optional. Support for this feature is defined by [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)::`vulkanMemoryModel` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Additional Vulkan 1.2 Feature Support

In addition to the promoted extensions described above, Vulkan 1.2 added support for:

- SPIR-V version 1.4.
- SPIR-V version 1.5.
- The [`samplerMirrorClampToEdge`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-samplerMirrorClampToEdge) feature which indicates whether the implementation supports the [VK\_SAMPLER\_ADDRESS\_MODE\_MIRROR\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html) sampler address mode.
- The [`ShaderNonUniform`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-ShaderNonUniform) capability in SPIR-V version 1.5.
- The [`shaderOutputViewportIndex`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderOutputViewportIndex) feature which indicates that the [`ShaderViewportIndex`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-ShaderViewportIndex) capability can be used.
- The [`shaderOutputLayer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderOutputLayer) feature which indicates that the [`ShaderLayer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-ShaderLayer) capability can be used.
- The [`subgroupBroadcastDynamicId`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-subgroupBroadcastDynamicId) feature which allows the “Id” operand of `OpGroupNonUniformBroadcast` to be dynamically uniform within a subgroup, and the “Index” operand of `OpGroupNonUniformQuadBroadcast` to be dynamically uniform within a derivative group, in shader modules of version 1.5 or higher.
- The [`drawIndirectCount`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-drawIndirectCount) feature which indicates whether the [vkCmdDrawIndirectCount](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirectCount.html) and [vkCmdDrawIndexedIndirectCount](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirectCount.html) functions can be used.
- The [`descriptorIndexing`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorIndexing) feature which indicates the implementation supports the minimum number of descriptor indexing features as defined in the [Feature Requirements](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-requirements) section.
- The [`samplerFilterMinmax`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-samplerFilterMinmax) feature which indicates whether the implementation supports the minimum number of image formats that support the [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_MINMAX\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) feature bit as defined by the [`filterMinmaxSingleComponentFormats`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-filterMinmaxSingleComponentFormats-minimum-requirements) property minimum requirements.
- The [`framebufferIntegerColorSampleCounts`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-framebufferIntegerColorSampleCounts) limit which indicates the color sample counts that are supported for all framebuffer color attachments with integer formats.

### New Macros

- [VK\_API\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_2.html)

### New Commands

- [vkCmdBeginRenderPass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass2.html)
- [vkCmdDrawIndexedIndirectCount](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirectCount.html)
- [vkCmdDrawIndirectCount](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirectCount.html)
- [vkCmdEndRenderPass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRenderPass2.html)
- [vkCmdNextSubpass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass2.html)
- [vkCreateRenderPass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateRenderPass2.html)
- [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html)
- [vkGetBufferOpaqueCaptureAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferOpaqueCaptureAddress.html)
- [vkGetDeviceMemoryOpaqueCaptureAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceMemoryOpaqueCaptureAddress.html)
- [vkGetSemaphoreCounterValue](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSemaphoreCounterValue.html)
- [vkResetQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetQueryPool.html)
- [vkSignalSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/vkSignalSemaphore.html)
- [vkWaitSemaphores](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitSemaphores.html)

### New Structures

- [VkAttachmentDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription2.html)
- [VkAttachmentReference2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference2.html)
- [VkBufferDeviceAddressInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferDeviceAddressInfo.html)
- [VkConformanceVersion](https://docs.vulkan.org/refpages/latest/refpages/source/VkConformanceVersion.html)
- [VkDeviceMemoryOpaqueCaptureAddressInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryOpaqueCaptureAddressInfo.html)
- [VkFramebufferAttachmentImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferAttachmentImageInfo.html)
- [VkRenderPassCreateInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo2.html)
- [VkSemaphoreSignalInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSignalInfo.html)
- [VkSemaphoreWaitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitInfo.html)
- [VkSubpassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassBeginInfo.html)
- [VkSubpassDependency2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDependency2.html)
- [VkSubpassDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription2.html)
- [VkSubpassEndInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassEndInfo.html)
- Extending [VkAttachmentDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription2.html):

  - [VkAttachmentDescriptionStencilLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionStencilLayout.html)
- Extending [VkAttachmentReference2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference2.html):

  - [VkAttachmentReferenceStencilLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReferenceStencilLayout.html)
- Extending [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html):

  - [VkBufferOpaqueCaptureAddressCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferOpaqueCaptureAddressCreateInfo.html)
- Extending [VkDescriptorSetAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAllocateInfo.html):

  - [VkDescriptorSetVariableDescriptorCountAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetVariableDescriptorCountAllocateInfo.html)
- Extending [VkDescriptorSetLayoutCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateInfo.html):

  - [VkDescriptorSetLayoutBindingFlagsCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBindingFlagsCreateInfo.html)
- Extending [VkDescriptorSetLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutSupport.html):

  - [VkDescriptorSetVariableDescriptorCountLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetVariableDescriptorCountLayoutSupport.html)
- Extending [VkFramebufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateInfo.html):

  - [VkFramebufferAttachmentsCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferAttachmentsCreateInfo.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html):

  - [VkImageStencilUsageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageStencilUsageCreateInfo.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html), [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html):

  - [VkImageFormatListCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatListCreateInfo.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkMemoryOpaqueCaptureAddressAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryOpaqueCaptureAddressAllocateInfo.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevice8BitStorageFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice8BitStorageFeatures.html)
  - [VkPhysicalDeviceBufferDeviceAddressFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBufferDeviceAddressFeatures.html)
  - [VkPhysicalDeviceDescriptorIndexingFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorIndexingFeatures.html)
  - [VkPhysicalDeviceHostQueryResetFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHostQueryResetFeatures.html)
  - [VkPhysicalDeviceImagelessFramebufferFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImagelessFramebufferFeatures.html)
  - [VkPhysicalDeviceScalarBlockLayoutFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceScalarBlockLayoutFeatures.html)
  - [VkPhysicalDeviceSeparateDepthStencilLayoutsFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSeparateDepthStencilLayoutsFeatures.html)
  - [VkPhysicalDeviceShaderAtomicInt64Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderAtomicInt64Features.html)
  - [VkPhysicalDeviceShaderFloat16Int8Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderFloat16Int8Features.html)
  - [VkPhysicalDeviceShaderSubgroupExtendedTypesFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderSubgroupExtendedTypesFeatures.html)
  - [VkPhysicalDeviceTimelineSemaphoreFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTimelineSemaphoreFeatures.html)
  - [VkPhysicalDeviceUniformBufferStandardLayoutFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceUniformBufferStandardLayoutFeatures.html)
  - [VkPhysicalDeviceVulkan11Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Features.html)
  - [VkPhysicalDeviceVulkan12Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Features.html)
  - [VkPhysicalDeviceVulkanMemoryModelFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkanMemoryModelFeatures.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceDepthStencilResolveProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDepthStencilResolveProperties.html)
  - [VkPhysicalDeviceDescriptorIndexingProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorIndexingProperties.html)
  - [VkPhysicalDeviceDriverProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDriverProperties.html)
  - [VkPhysicalDeviceFloatControlsProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFloatControlsProperties.html)
  - [VkPhysicalDeviceSamplerFilterMinmaxProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSamplerFilterMinmaxProperties.html)
  - [VkPhysicalDeviceTimelineSemaphoreProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTimelineSemaphoreProperties.html)
  - [VkPhysicalDeviceVulkan11Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Properties.html)
  - [VkPhysicalDeviceVulkan12Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Properties.html)
- Extending [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html):

  - [VkRenderPassAttachmentBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassAttachmentBeginInfo.html)
- Extending [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html):

  - [VkSamplerReductionModeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionModeCreateInfo.html)
- Extending [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html), [VkPhysicalDeviceExternalSemaphoreInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalSemaphoreInfo.html):

  - [VkSemaphoreTypeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfo.html)
- Extending [VkSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html), [VkBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindSparseInfo.html):

  - [VkTimelineSemaphoreSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimelineSemaphoreSubmitInfo.html)
- Extending [VkSubpassDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription2.html):

  - [VkSubpassDescriptionDepthStencilResolve](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolve.html)

### New Enums

- [VkDescriptorBindingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlagBits.html)
- [VkDriverId](https://docs.vulkan.org/refpages/latest/refpages/source/VkDriverId.html)
- [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html)
- [VkSamplerReductionMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerReductionMode.html)
- [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html)
- [VkSemaphoreWaitFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlagBits.html)
- [VkShaderFloatControlsIndependence](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderFloatControlsIndependence.html)

### New Bitmasks

- [VkDescriptorBindingFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorBindingFlags.html)
- [VkResolveModeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlags.html)
- [VkSemaphoreWaitFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlags.html)

### New Enum Constants

- [VK\_MAX\_DRIVER\_INFO\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DRIVER_INFO_SIZE.html)
- [VK\_MAX\_DRIVER\_NAME\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DRIVER_NAME_SIZE.html)
- Extending [VkBufferCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html):

  - [VK\_BUFFER\_CREATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html)
- Extending [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html):

  - [VK\_BUFFER\_USAGE\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
- Extending [VkDescriptorPoolCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html):

  - [VK\_DESCRIPTOR\_POOL\_CREATE\_UPDATE\_AFTER\_BIND\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateFlagBits.html)
- Extending [VkDescriptorSetLayoutCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html):

  - [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_UPDATE\_AFTER\_BIND\_POOL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html)
- Extending [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_MINMAX\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- Extending [VkFramebufferCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlagBits.html):

  - [VK\_FRAMEBUFFER\_CREATE\_IMAGELESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlagBits.html)
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkMemoryAllocateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBits.html):

  - [VK\_MEMORY\_ALLOCATE\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html)
  - [VK\_MEMORY\_ALLOCATE\_DEVICE\_ADDRESS\_CAPTURE\_REPLAY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBitsKHR.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_FRAGMENTATION](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
  - [VK\_ERROR\_INVALID\_OPAQUE\_CAPTURE\_ADDRESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkSamplerAddressMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html):

  - [VK\_SAMPLER\_ADDRESS\_MODE\_MIRROR\_CLAMP\_TO\_EDGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerAddressMode.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ATTACHMENT\_DESCRIPTION\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ATTACHMENT\_DESCRIPTION\_STENCIL\_LAYOUT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ATTACHMENT\_REFERENCE\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ATTACHMENT\_REFERENCE\_STENCIL\_LAYOUT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BUFFER\_DEVICE\_ADDRESS\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BUFFER\_OPAQUE\_CAPTURE\_ADDRESS\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_SET\_LAYOUT\_BINDING\_FLAGS\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_SET\_VARIABLE\_DESCRIPTOR\_COUNT\_ALLOCATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_SET\_VARIABLE\_DESCRIPTOR\_COUNT\_LAYOUT\_SUPPORT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_MEMORY\_OPAQUE\_CAPTURE\_ADDRESS\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_FRAMEBUFFER\_ATTACHMENTS\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_FRAMEBUFFER\_ATTACHMENT\_IMAGE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_FORMAT\_LIST\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_STENCIL\_USAGE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_OPAQUE\_CAPTURE\_ADDRESS\_ALLOCATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_8BIT\_STORAGE\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_BUFFER\_DEVICE\_ADDRESS\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DEPTH\_STENCIL\_RESOLVE\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DESCRIPTOR\_INDEXING\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DESCRIPTOR\_INDEXING\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DRIVER\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FLOAT\_CONTROLS\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_HOST\_QUERY\_RESET\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGELESS\_FRAMEBUFFER\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SAMPLER\_FILTER\_MINMAX\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SCALAR\_BLOCK\_LAYOUT\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SEPARATE\_DEPTH\_STENCIL\_LAYOUTS\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_ATOMIC\_INT64\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_FLOAT16\_INT8\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_SUBGROUP\_EXTENDED\_TYPES\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TIMELINE\_SEMAPHORE\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TIMELINE\_SEMAPHORE\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_UNIFORM\_BUFFER\_STANDARD\_LAYOUT\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_1\_1\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_1\_1\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_1\_2\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_1\_2\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_MEMORY\_MODEL\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_ATTACHMENT\_BEGIN\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_CREATE\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_REDUCTION\_MODE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SEMAPHORE\_SIGNAL\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SEMAPHORE\_TYPE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SEMAPHORE\_WAIT\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_BEGIN\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_DEPENDENCY\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_DESCRIPTION\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_DESCRIPTION\_DEPTH\_STENCIL\_RESOLVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBPASS\_END\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TIMELINE\_SEMAPHORE\_SUBMIT\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html)
