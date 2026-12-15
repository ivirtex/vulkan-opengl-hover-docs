[**VK_VERSION_1_1**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html) — Vulkan version 1.1

## Description

Vulkan Version 1.1 [promoted](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-compatibility-promotion) a number of key extensions into the core API:

- [VK\_KHR\_16bit\_storage](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_16bit_storage.html)
- [VK\_KHR\_bind\_memory2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_bind_memory2.html)
- [VK\_KHR\_dedicated\_allocation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dedicated_allocation.html)
- [VK\_KHR\_descriptor\_update\_template](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_descriptor_update_template.html)
- [VK\_KHR\_device\_group](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_group.html)
- [VK\_KHR\_device\_group\_creation](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_group_creation.html)
- [VK\_KHR\_external\_fence](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence.html)
- [VK\_KHR\_external\_fence\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_fence_capabilities.html)
- [VK\_KHR\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory.html)
- [VK\_KHR\_external\_memory\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_memory_capabilities.html)
- [VK\_KHR\_external\_semaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore.html)
- [VK\_KHR\_external\_semaphore\_capabilities](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_external_semaphore_capabilities.html)
- [VK\_KHR\_get\_memory\_requirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_memory_requirements2.html)
- [VK\_KHR\_get\_physical\_device\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_physical_device_properties2.html)
- [VK\_KHR\_maintenance1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance1.html)
- [VK\_KHR\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance2.html)
- [VK\_KHR\_maintenance3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance3.html)
- [VK\_KHR\_multiview](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_multiview.html)
- [VK\_KHR\_relaxed\_block\_layout](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_relaxed_block_layout.html)
- [VK\_KHR\_sampler\_ycbcr\_conversion](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_sampler_ycbcr_conversion.html)
- [VK\_KHR\_shader\_draw\_parameters](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_draw_parameters.html)
- [VK\_KHR\_storage\_buffer\_storage\_class](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_storage_buffer_storage_class.html)
- [VK\_KHR\_variable\_pointers](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_variable_pointers.html)

All differences in behavior between these extensions and the corresponding Vulkan 1.1 functionality are summarized below.

Differences Relative to `VK_KHR_16bit_storage`

If the `VK_KHR_16bit_storage` extension is not supported, support for the [`storageBuffer16BitAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-storageBuffer16BitAccess) feature is optional. Support for this feature is defined by [VkPhysicalDevice16BitStorageFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice16BitStorageFeatures.html)::`storageBuffer16BitAccess` or [VkPhysicalDeviceVulkan11Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Features.html)::`storageBuffer16BitAccess` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_KHR_sampler_ycbcr_conversion`

If the `VK_KHR_sampler_ycbcr_conversion` extension is not supported, support for the [`samplerYcbcrConversion`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-samplerYcbcrConversion) feature is optional. Support for this feature is defined by [VkPhysicalDeviceSamplerYcbcrConversionFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSamplerYcbcrConversionFeatures.html)::`samplerYcbcrConversion` or [VkPhysicalDeviceVulkan11Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Features.html)::`samplerYcbcrConversion` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_KHR_shader_draw_parameters`

If the `VK_KHR_shader_draw_parameters` extension is not supported, support for the [`SPV_KHR_shader_draw_parameters`](https://github.khronos.org/SPIRV-Registry/extensions/KHR/SPV_KHR_shader_draw_parameters.html) SPIR-V extension is optional. Support for this feature is defined by [VkPhysicalDeviceShaderDrawParametersFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderDrawParametersFeatures.html)::`shaderDrawParameters` or [VkPhysicalDeviceVulkan11Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Features.html)::`shaderDrawParameters` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Differences Relative to `VK_KHR_variable_pointers`

If the `VK_KHR_variable_pointers` extension is not supported, support for the [`variablePointersStorageBuffer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-variablePointersStorageBuffer) feature is optional. Support for this feature is defined by [VkPhysicalDeviceVariablePointersFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVariablePointersFeatures.html)::`variablePointersStorageBuffer` or [VkPhysicalDeviceVulkan11Features](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Features.html)::`variablePointersStorageBuffer` when queried via [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html).

Additional Vulkan 1.1 Feature Support

In addition to the promoted extensions described above, Vulkan 1.1 added support for:

- SPIR-V version 1.1
- SPIR-V version 1.2
- SPIR-V version 1.3
- The [group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-group-operations) and [subgroup scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-scope-subgroup).
- The [protected memory](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-protected-memory) feature.
- A new command to enumerate the instance version: [vkEnumerateInstanceVersion](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateInstanceVersion.html).
- The [VkPhysicalDeviceShaderDrawParametersFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderDrawParametersFeatures.html) feature query structure (where the `VK_KHR_shader_draw_parameters` extension did not have one).

### New Macros

- [VK\_API\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_1.html)

### New Object Types

- [VkDescriptorUpdateTemplate](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplate.html)
- [VkSamplerYcbcrConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversion.html)

### New Commands

- [vkBindBufferMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindBufferMemory2.html)
- [vkBindImageMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindImageMemory2.html)
- [vkCmdDispatchBase](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchBase.html)
- [vkCmdSetDeviceMask](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDeviceMask.html)
- [vkCreateDescriptorUpdateTemplate](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDescriptorUpdateTemplate.html)
- [vkCreateSamplerYcbcrConversion](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSamplerYcbcrConversion.html)
- [vkDestroyDescriptorUpdateTemplate](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyDescriptorUpdateTemplate.html)
- [vkDestroySamplerYcbcrConversion](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySamplerYcbcrConversion.html)
- [vkEnumerateInstanceVersion](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateInstanceVersion.html)
- [vkEnumeratePhysicalDeviceGroups](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumeratePhysicalDeviceGroups.html)
- [vkGetBufferMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferMemoryRequirements2.html)
- [vkGetDescriptorSetLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorSetLayoutSupport.html)
- [vkGetDeviceGroupPeerMemoryFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupPeerMemoryFeatures.html)
- [vkGetDeviceQueue2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceQueue2.html)
- [vkGetImageMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageMemoryRequirements2.html)
- [vkGetImageSparseMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSparseMemoryRequirements2.html)
- [vkGetPhysicalDeviceExternalBufferProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalBufferProperties.html)
- [vkGetPhysicalDeviceExternalFenceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalFenceProperties.html)
- [vkGetPhysicalDeviceExternalSemaphoreProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalSemaphoreProperties.html)
- [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html)
- [vkGetPhysicalDeviceFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties2.html)
- [vkGetPhysicalDeviceImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties2.html)
- [vkGetPhysicalDeviceMemoryProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceMemoryProperties2.html)
- [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html)
- [vkGetPhysicalDeviceQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyProperties2.html)
- [vkGetPhysicalDeviceSparseImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceSparseImageFormatProperties2.html)
- [vkTrimCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkTrimCommandPool.html)
- [vkUpdateDescriptorSetWithTemplate](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateDescriptorSetWithTemplate.html)

### New Structures

- [VkBindBufferMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryInfo.html)
- [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html)
- [VkBufferMemoryRequirementsInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryRequirementsInfo2.html)
- [VkDescriptorSetLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutSupport.html)
- [VkDescriptorUpdateTemplateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateCreateInfo.html)
- [VkDescriptorUpdateTemplateEntry](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateEntry.html)
- [VkDeviceQueueInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueInfo2.html)
- [VkExternalBufferProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalBufferProperties.html)
- [VkExternalFenceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceProperties.html)
- [VkExternalMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryProperties.html)
- [VkExternalSemaphoreProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreProperties.html)
- [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html)
- [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html)
- [VkImageMemoryRequirementsInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryRequirementsInfo2.html)
- [VkImageSparseMemoryRequirementsInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSparseMemoryRequirementsInfo2.html)
- [VkInputAttachmentAspectReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkInputAttachmentAspectReference.html)
- [VkMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2.html)
- [VkPhysicalDeviceExternalBufferInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalBufferInfo.html)
- [VkPhysicalDeviceExternalFenceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalFenceInfo.html)
- [VkPhysicalDeviceExternalSemaphoreInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalSemaphoreInfo.html)
- [VkPhysicalDeviceGroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGroupProperties.html)
- [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html)
- [VkPhysicalDeviceMemoryProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties2.html)
- [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html)
- [VkPhysicalDeviceSparseImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSparseImageFormatInfo2.html)
- [VkQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyProperties2.html)
- [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html)
- [VkSparseImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageFormatProperties2.html)
- [VkSparseImageMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements2.html)
- Extending [VkBindBufferMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryInfo.html):

  - [VkBindBufferMemoryDeviceGroupInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryDeviceGroupInfo.html)
- Extending [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html):

  - [VkBindImageMemoryDeviceGroupInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryDeviceGroupInfo.html)
  - [VkBindImagePlaneMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImagePlaneMemoryInfo.html)
- Extending [VkBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindSparseInfo.html):

  - [VkDeviceGroupBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupBindSparseInfo.html)
- Extending [VkBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateInfo.html):

  - [VkExternalMemoryBufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryBufferCreateInfo.html)
- Extending [VkCommandBufferBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferBeginInfo.html):

  - [VkDeviceGroupCommandBufferBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupCommandBufferBeginInfo.html)
- Extending [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkDeviceGroupDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupDeviceCreateInfo.html)
  - [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html)
- Extending [VkFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceCreateInfo.html):

  - [VkExportFenceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportFenceCreateInfo.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html):

  - [VkExternalMemoryImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryImageCreateInfo.html)
- Extending [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html):

  - [VkExternalImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalImageFormatProperties.html)
  - [VkSamplerYcbcrConversionImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionImageFormatProperties.html)
- Extending [VkImageMemoryRequirementsInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryRequirementsInfo2.html):

  - [VkImagePlaneMemoryRequirementsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImagePlaneMemoryRequirementsInfo.html)
- Extending [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html):

  - [VkImageViewUsageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewUsageCreateInfo.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkExportMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMemoryAllocateInfo.html)
  - [VkMemoryAllocateFlagsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagsInfo.html)
  - [VkMemoryDedicatedAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDedicatedAllocateInfo.html)
- Extending [VkMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryRequirements2.html):

  - [VkMemoryDedicatedRequirements](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDedicatedRequirements.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevice16BitStorageFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice16BitStorageFeatures.html)
  - [VkPhysicalDeviceMultiviewFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMultiviewFeatures.html)
  - [VkPhysicalDeviceProtectedMemoryFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProtectedMemoryFeatures.html)
  - [VkPhysicalDeviceSamplerYcbcrConversionFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSamplerYcbcrConversionFeatures.html)
  - [VkPhysicalDeviceShaderDrawParameterFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderDrawParameterFeatures.html)
  - [VkPhysicalDeviceShaderDrawParametersFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderDrawParametersFeatures.html)
  - [VkPhysicalDeviceVariablePointerFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVariablePointerFeatures.html)
  - [VkPhysicalDeviceVariablePointersFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVariablePointersFeatures.html)
- Extending [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html):

  - [VkPhysicalDeviceExternalImageFormatInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalImageFormatInfo.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceIDProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIDProperties.html)
  - [VkPhysicalDeviceMaintenance3Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance3Properties.html)
  - [VkPhysicalDeviceMultiviewProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMultiviewProperties.html)
  - [VkPhysicalDevicePointClippingProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePointClippingProperties.html)
  - [VkPhysicalDeviceProtectedMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProtectedMemoryProperties.html)
  - [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)
- Extending [VkPipelineTessellationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationStateCreateInfo.html):

  - [VkPipelineTessellationDomainOriginStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationDomainOriginStateCreateInfo.html)
- Extending [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html), [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html):

  - [VkDeviceGroupRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupRenderPassBeginInfo.html)
- Extending [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html):

  - [VkRenderPassInputAttachmentAspectCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassInputAttachmentAspectCreateInfo.html)
  - [VkRenderPassMultiviewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassMultiviewCreateInfo.html)
- Extending [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html), [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html):

  - [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html)
- Extending [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html):

  - [VkExportSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportSemaphoreCreateInfo.html)
- Extending [VkSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html):

  - [VkDeviceGroupSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupSubmitInfo.html)
  - [VkProtectedSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkProtectedSubmitInfo.html)

### New Enums

- [VkChromaLocation](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocation.html)
- [VkDescriptorUpdateTemplateType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateType.html)
- [VkDeviceQueueCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html)
- [VkExternalFenceFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceFeatureFlagBits.html)
- [VkExternalFenceHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlagBits.html)
- [VkExternalMemoryFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlagBits.html)
- [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html)
- [VkExternalSemaphoreFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreFeatureFlagBits.html)
- [VkExternalSemaphoreHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlagBits.html)
- [VkFenceImportFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlagBits.html)
- [VkMemoryAllocateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlagBits.html)
- [VkPeerMemoryFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPeerMemoryFeatureFlagBits.html)
- [VkPointClippingBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehavior.html)
- [VkSamplerYcbcrModelConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversion.html)
- [VkSamplerYcbcrRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRange.html)
- [VkSemaphoreImportFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlagBits.html)
- [VkSubgroupFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html)
- [VkTessellationDomainOrigin](https://docs.vulkan.org/refpages/latest/refpages/source/VkTessellationDomainOrigin.html)

### New Bitmasks

- [VkCommandPoolTrimFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolTrimFlags.html)
- [VkDescriptorUpdateTemplateCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateCreateFlags.html)
- [VkExternalFenceFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceFeatureFlags.html)
- [VkExternalFenceHandleTypeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFenceHandleTypeFlags.html)
- [VkExternalMemoryFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryFeatureFlags.html)
- [VkExternalMemoryHandleTypeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlags.html)
- [VkExternalSemaphoreFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreFeatureFlags.html)
- [VkExternalSemaphoreHandleTypeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalSemaphoreHandleTypeFlags.html)
- [VkFenceImportFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFenceImportFlags.html)
- [VkMemoryAllocateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateFlags.html)
- [VkPeerMemoryFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPeerMemoryFeatureFlags.html)
- [VkSemaphoreImportFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreImportFlags.html)
- [VkSubgroupFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlags.html)

### New Enum Constants

- [VK\_LUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_LUID_SIZE.html)
- [VK\_MAX\_DEVICE\_GROUP\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DEVICE_GROUP_SIZE.html)
- [VK\_QUEUE\_FAMILY\_EXTERNAL](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QUEUE_FAMILY_EXTERNAL.html)
- Extending [VkBufferCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html):

  - [VK\_BUFFER\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCreateFlagBits.html)
- Extending [VkCommandPoolCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateFlagBits.html):

  - [VK\_COMMAND\_POOL\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateFlagBits.html)
- Extending [VkDependencyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html):

  - [VK\_DEPENDENCY\_DEVICE\_GROUP\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html)
  - [VK\_DEPENDENCY\_VIEW\_LOCAL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html)
- Extending [VkDeviceQueueCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html):

  - [VK\_DEVICE\_QUEUE\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateFlagBits.html)
- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_B10X6G10X6R10X6G10X6\_422\_UNORM\_4PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_B12X4G12X4R12X4G12X4\_422\_UNORM\_4PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_B16G16R16G16\_422\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_B8G8R8G8\_422\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6B10X6G10X6R10X6\_422\_UNORM\_4PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6R10X6\_2PLANE\_420\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6R10X6\_2PLANE\_422\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6\_R10X6\_3PLANE\_420\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6\_R10X6\_3PLANE\_422\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G10X6\_B10X6\_R10X6\_3PLANE\_444\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4B12X4G12X4R12X4\_422\_UNORM\_4PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4R12X4\_2PLANE\_420\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4R12X4\_2PLANE\_422\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4\_R12X4\_3PLANE\_420\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4\_R12X4\_3PLANE\_422\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G12X4\_B12X4\_R12X4\_3PLANE\_444\_UNORM\_3PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16B16G16R16\_422\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16R16\_2PLANE\_420\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16R16\_2PLANE\_422\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16\_R16\_3PLANE\_420\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16\_R16\_3PLANE\_422\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G16\_B16\_R16\_3PLANE\_444\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8B8G8R8\_422\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8R8\_2PLANE\_420\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8R8\_2PLANE\_422\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8\_R8\_3PLANE\_420\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8\_R8\_3PLANE\_422\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G8\_B8\_R8\_3PLANE\_444\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R10X6G10X6B10X6A10X6\_UNORM\_4PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R10X6G10X6\_UNORM\_2PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R10X6\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R12X4G12X4B12X4A12X4\_UNORM\_4PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R12X4G12X4\_UNORM\_2PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R12X4\_UNORM\_PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- Extending [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

  - [VK\_FORMAT\_FEATURE\_COSITED\_CHROMA\_SAMPLES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_MIDPOINT\_CHROMA\_SAMPLES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_CHROMA\_RECONSTRUCTION\_EXPLICIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_CHROMA\_RECONSTRUCTION\_EXPLICIT\_FORCEABLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_LINEAR\_FILTER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_YCBCR\_CONVERSION\_SEPARATE\_RECONSTRUCTION\_FILTER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_TRANSFER\_DST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_TRANSFER\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- Extending [VkImageAspectFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html):

  - [VK\_IMAGE\_ASPECT\_PLANE\_0\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
  - [VK\_IMAGE\_ASPECT\_PLANE\_1\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
  - [VK\_IMAGE\_ASPECT\_PLANE\_2\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_2D\_ARRAY\_COMPATIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
  - [VK\_IMAGE\_CREATE\_ALIAS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
  - [VK\_IMAGE\_CREATE\_BLOCK\_TEXEL\_VIEW\_COMPATIBLE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
  - [VK\_IMAGE\_CREATE\_DISJOINT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
  - [VK\_IMAGE\_CREATE\_EXTENDED\_USAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
  - [VK\_IMAGE\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
  - [VK\_IMAGE\_CREATE\_SPLIT\_INSTANCE\_BIND\_REGIONS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_STENCIL\_READ\_ONLY\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_STENCIL\_ATTACHMENT\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkMemoryHeapFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html):

  - [VK\_MEMORY\_HEAP\_MULTI\_INSTANCE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html)
- Extending [VkMemoryPropertyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html):

  - [VK\_MEMORY\_PROPERTY\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html)
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_DESCRIPTOR\_UPDATE\_TEMPLATE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
  - [VK\_OBJECT\_TYPE\_SAMPLER\_YCBCR\_CONVERSION](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkPipelineCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html):

  - [VK\_PIPELINE\_CREATE\_DISPATCH\_BASE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
  - [VK\_PIPELINE\_CREATE\_DISPATCH\_BASE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
  - [VK\_PIPELINE\_CREATE\_VIEW\_INDEX\_FROM\_DEVICE\_INDEX\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html)
- Extending [VkQueueFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html):

  - [VK\_QUEUE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_INVALID\_EXTERNAL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
  - [VK\_ERROR\_OUT\_OF\_POOL\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_BUFFER\_MEMORY\_DEVICE\_GROUP\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_BUFFER\_MEMORY\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_IMAGE\_MEMORY\_DEVICE\_GROUP\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_IMAGE\_MEMORY\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_IMAGE\_PLANE\_MEMORY\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BUFFER\_MEMORY\_REQUIREMENTS\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_SET\_LAYOUT\_SUPPORT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_UPDATE\_TEMPLATE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_BIND\_SPARSE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_COMMAND\_BUFFER\_BEGIN\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_DEVICE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_RENDER\_PASS\_BEGIN\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_SUBMIT\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_QUEUE\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_FENCE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_MEMORY\_ALLOCATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXPORT\_SEMAPHORE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_BUFFER\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_FENCE\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_IMAGE\_FORMAT\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_MEMORY\_BUFFER\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_MEMORY\_IMAGE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_SEMAPHORE\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_FORMAT\_PROPERTIES\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_FORMAT\_PROPERTIES\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_MEMORY\_REQUIREMENTS\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_PLANE\_MEMORY\_REQUIREMENTS\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_SPARSE\_MEMORY\_REQUIREMENTS\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_VIEW\_USAGE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_ALLOCATE\_FLAGS\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_DEDICATED\_ALLOCATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_DEDICATED\_REQUIREMENTS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_REQUIREMENTS\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_16BIT\_STORAGE\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTERNAL\_BUFFER\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTERNAL\_FENCE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTERNAL\_IMAGE\_FORMAT\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTERNAL\_SEMAPHORE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FEATURES\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_GROUP\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_ID\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_FORMAT\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_3\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MEMORY\_PROPERTIES\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MULTIVIEW\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MULTIVIEW\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_POINT\_CLIPPING\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PROPERTIES\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PROTECTED\_MEMORY\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PROTECTED\_MEMORY\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SAMPLER\_YCBCR\_CONVERSION\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_DRAW\_PARAMETERS\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_DRAW\_PARAMETER\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SPARSE\_IMAGE\_FORMAT\_INFO\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SUBGROUP\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VARIABLE\_POINTERS\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VARIABLE\_POINTER\_FEATURES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_TESSELLATION\_DOMAIN\_ORIGIN\_STATE\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PROTECTED\_SUBMIT\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUEUE\_FAMILY\_PROPERTIES\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_INPUT\_ATTACHMENT\_ASPECT\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_MULTIVIEW\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_YCBCR\_CONVERSION\_CREATE\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_YCBCR\_CONVERSION\_IMAGE\_FORMAT\_PROPERTIES](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_YCBCR\_CONVERSION\_INFO](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SPARSE\_IMAGE\_FORMAT\_PROPERTIES\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SPARSE\_IMAGE\_MEMORY\_REQUIREMENTS\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html)
