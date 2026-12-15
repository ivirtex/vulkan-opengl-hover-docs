[**VK_ARM_tensors**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html) — device extension

## Description

This extension adds support for tensors.

## New Object Types

- [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html)
- [VkTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewARM.html)

## New Commands

- [vkBindTensorMemoryARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindTensorMemoryARM.html)
- [vkCmdCopyTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyTensorARM.html)
- [vkCreateTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateTensorARM.html)
- [vkCreateTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateTensorViewARM.html)
- [vkDestroyTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyTensorARM.html)
- [vkDestroyTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyTensorViewARM.html)
- [vkGetDeviceTensorMemoryRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceTensorMemoryRequirementsARM.html)
- [vkGetPhysicalDeviceExternalTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalTensorPropertiesARM.html)
- [vkGetTensorMemoryRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorMemoryRequirementsARM.html)

If [VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html) is supported:

- [vkGetTensorOpaqueCaptureDescriptorDataARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorOpaqueCaptureDescriptorDataARM.html)
- [vkGetTensorViewOpaqueCaptureDescriptorDataARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorViewOpaqueCaptureDescriptorDataARM.html)

## New Structures

- [VkBindTensorMemoryInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindTensorMemoryInfoARM.html)
- [VkCopyTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyTensorInfoARM.html)
- [VkDeviceTensorMemoryRequirementsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceTensorMemoryRequirementsARM.html)
- [VkExternalTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalTensorPropertiesARM.html)
- [VkPhysicalDeviceExternalTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalTensorInfoARM.html)
- [VkTensorCopyARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCopyARM.html)
- [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html)
- [VkTensorMemoryRequirementsInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorMemoryRequirementsInfoARM.html)
- [VkTensorViewCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateInfoARM.html)
- Extending [VkDataGraphPipelineResourceInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineResourceInfoARM.html), [VkDataGraphPipelineConstantARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineConstantARM.html):

  - [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)
- Extending [VkDependencyInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyInfo.html):

  - [VkTensorDependencyInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDependencyInfoARM.html)
  - [VkTensorMemoryBarrierARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorMemoryBarrierARM.html)
- Extending [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html):

  - [VkTensorFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorFormatPropertiesARM.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkMemoryDedicatedAllocateInfoTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryDedicatedAllocateInfoTensorARM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceTensorFeaturesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTensorFeaturesARM.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTensorPropertiesARM.html)
- Extending [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html):

  - [VkExternalMemoryTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryTensorCreateInfoARM.html)
- Extending [VkWriteDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSet.html):

  - [VkWriteDescriptorSetTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetTensorARM.html)

If [VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html) is supported:

- [VkTensorCaptureDescriptorDataInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCaptureDescriptorDataInfoARM.html)
- [VkTensorViewCaptureDescriptorDataInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCaptureDescriptorDataInfoARM.html)
- Extending [VkDescriptorGetInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorGetInfoEXT.html):

  - [VkDescriptorGetTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorGetTensorInfoARM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDescriptorBufferTensorFeaturesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorBufferTensorFeaturesARM.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceDescriptorBufferTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorBufferTensorPropertiesARM.html)

If [VK\_EXT\_frame\_boundary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_frame_boundary.html) is supported:

- Extending [VkSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html), [VkSubmitInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo2.html), [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html), [VkBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindSparseInfo.html):

  - [VkFrameBoundaryTensorsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryTensorsARM.html)

## New Enums

- [VkTensorCreateFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html)
- [VkTensorTilingARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html)
- [VkTensorUsageFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html)
- [VkTensorViewCreateFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateFlagBitsARM.html)

## New Bitmasks

- [VkTensorCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagsARM.html)
- [VkTensorUsageFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagsARM.html)
- [VkTensorViewCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateFlagsARM.html)

## New Enum Constants

- `VK_ARM_TENSORS_EXTENSION_NAME`
- `VK_ARM_TENSORS_SPEC_VERSION`
- Extending [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html):

  - [VK\_DESCRIPTOR\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_R8\_BOOL\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_TENSOR\_IMAGE\_ALIASING\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_TENSOR\_SHADER\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_TENSOR\_ALIASING\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html):

  - [VK\_IMAGE\_USAGE\_TENSOR\_ALIASING\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
  - [VK\_OBJECT\_TYPE\_TENSOR\_VIEW\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_TENSOR\_MEMORY\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_TENSOR\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_TENSOR\_MEMORY\_REQUIREMENTS\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_MEMORY\_TENSOR\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_TENSOR\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_DEDICATED\_ALLOCATE\_INFO\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTERNAL\_TENSOR\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TENSOR\_FEATURES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TENSOR\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_COPY\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_DEPENDENCY\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_DESCRIPTION\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_FORMAT\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_MEMORY\_BARRIER\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_MEMORY\_REQUIREMENTS\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_VIEW\_CREATE\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_WRITE\_DESCRIPTOR\_SET\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_GET\_TENSOR\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DESCRIPTOR\_BUFFER\_TENSOR\_FEATURES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DESCRIPTOR\_BUFFER\_TENSOR\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_CAPTURE\_DESCRIPTOR\_DATA\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TENSOR\_VIEW\_CAPTURE\_DESCRIPTOR\_DATA\_INFO\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkTensorCreateFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html):

  - [VK\_TENSOR\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html)
- Extending [VkTensorViewCreateFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateFlagBitsARM.html):

  - [VK\_TENSOR\_VIEW\_CREATE\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateFlagBitsARM.html)

If [VK\_EXT\_frame\_boundary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_frame_boundary.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_FRAME\_BOUNDARY\_TENSORS\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_shader\_float8](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_float8.html) is supported:

- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_R8\_SFLOAT\_FPENCODING\_FLOAT8E4M3\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R8\_SFLOAT\_FPENCODING\_FLOAT8E5M2\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

If [VK\_KHR\_shader\_bfloat16](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_bfloat16.html) is supported:

- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_R16\_SFLOAT\_FPENCODING\_BFLOAT16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

## New SPIR-V Capabilities

- [`TensorsARM`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-TensorsARM)
- [`StorageTensorArrayDynamicIndexingARM`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-StorageTensorArrayDynamicIndexingARM)
- [`StorageTensorArrayNonUniformIndexingARM`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-StorageTensorArrayNonUniformIndexingARM)
