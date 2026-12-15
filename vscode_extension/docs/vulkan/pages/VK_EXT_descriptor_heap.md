[**VK_EXT_descriptor_heap**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html) — device extension

## Description

This extension allows explicit management of descriptors, and the memory used to store descriptors, conceptualised as descriptor heaps. Descriptor heap memory can be accessed as any other memory, enabling management of descriptors on both CPU and the GPU.

This extension was developed based on issues discovered with [VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html). There are more constraints on how it is implemented, to provide more portable guarantees and more predictable performance characteristics. For instance, rather than an arbitrary number of sampler or resource buffers, there is exactly one sampler heap and exactly one resource heap.

This extension also eliminates descriptor sets and pipeline layouts completely; instead applications can look descriptors up solely by their offset into a heap. Shaders still using descriptor set and binding decorations can still be mapped to heaps through an API that maps set and binding decorations to heap offsets, either as constants or through push data. This new mapping API also enables a much more straightforward mapping to HLSL shaders using the root signature and descriptor table interfaces.

The push constant API has also been replaced with the *push data* interface, which aims to provide much more clarity about how data is passed to the shader, without requiring any mapping information to be provided during pipeline or shader creation. Mappings are still available for shaders written for the legacy interface.

There is also a much clearer path for mapping shader constant data, with two recommended options for mapping constant data through push data; either directly in push data, or through a device address stored in push data, both of which can be mapped to shaders with set and binding interfaces.

## New Object Types

- [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html)

## New Commands

- [vkCmdBindResourceHeapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindResourceHeapEXT.html)
- [vkCmdBindSamplerHeapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindSamplerHeapEXT.html)
- [vkCmdPushDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDataEXT.html)
- [vkGetImageOpaqueCaptureDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageOpaqueCaptureDataEXT.html)
- [vkGetPhysicalDeviceDescriptorSizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceDescriptorSizeEXT.html)
- [vkWriteResourceDescriptorsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteResourceDescriptorsEXT.html)
- [vkWriteSamplerDescriptorsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteSamplerDescriptorsEXT.html)

If [VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html) is supported:

- [vkGetTensorOpaqueCaptureDataARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetTensorOpaqueCaptureDataARM.html)

If [VK\_EXT\_custom\_border\_color](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_custom_border_color.html) is supported:

- [vkRegisterCustomBorderColorEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkRegisterCustomBorderColorEXT.html)
- [vkUnregisterCustomBorderColorEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnregisterCustomBorderColorEXT.html)

## New Structures

- [VkBindHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindHeapInfoEXT.html)
- [VkDescriptorMappingSourceConstantOffsetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceConstantOffsetEXT.html)
- [VkDescriptorMappingSourceHeapDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceHeapDataEXT.html)
- [VkDescriptorMappingSourceIndirectAddressEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectAddressEXT.html)
- [VkDescriptorMappingSourceIndirectIndexArrayEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectIndexArrayEXT.html)
- [VkDescriptorMappingSourceIndirectIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectIndexEXT.html)
- [VkDescriptorMappingSourcePushIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourcePushIndexEXT.html)
- [VkDescriptorMappingSourceShaderRecordIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceShaderRecordIndexEXT.html)
- [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html)
- [VkDeviceAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddressRangeEXT.html)
- [VkHostAddressRangeConstEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeConstEXT.html)
- [VkHostAddressRangeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeEXT.html)
- [VkImageDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageDescriptorInfoEXT.html)
- [VkPushDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html)
- [VkResourceDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorInfoEXT.html)
- [VkTensorViewCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateInfoARM.html)
- [VkTexelBufferDescriptorInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkTexelBufferDescriptorInfoEXT.html)
- Extending [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html):

  - [VkCommandBufferInheritanceDescriptorHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceDescriptorHeapInfoEXT.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html):

  - [VkOpaqueCaptureDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDataCreateInfoEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDescriptorHeapFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorHeapFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceDescriptorHeapPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorHeapPropertiesEXT.html)
- Extending [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html), [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html):

  - [VkShaderDescriptorSetAndBindingMappingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderDescriptorSetAndBindingMappingInfoEXT.html)

If [VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html) is supported:

- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceDescriptorHeapTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorHeapTensorPropertiesARM.html)

If [VK\_EXT\_custom\_border\_color](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_custom_border_color.html) is supported:

- Extending [VkSamplerCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateInfo.html):

  - [VkSamplerCustomBorderColorIndexCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCustomBorderColorIndexCreateInfoEXT.html)

If [VK\_EXT\_fragment\_density\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map.html) is supported:

- Extending [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html):

  - [VkSubsampledImageFormatPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubsampledImageFormatPropertiesEXT.html)

If [VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html) is supported:

- Extending [VkIndirectCommandsLayoutTokenNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenNV.html):

  - [VkIndirectCommandsLayoutPushDataTokenNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutPushDataTokenNV.html)

## New Unions

- [VkDescriptorMappingSourceDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceDataEXT.html)
- [VkResourceDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResourceDescriptorDataEXT.html)

## New Enums

- [VkDescriptorMappingSourceEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html)
- [VkSpirvResourceTypeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html)

## New Bitmasks

- [VkSpirvResourceTypeFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagsEXT.html)
- [VkTensorViewCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCreateFlagsARM.html)

## New Enum Constants

- `VK_EXT_DESCRIPTOR_HEAP_EXTENSION_NAME`
- `VK_EXT_DESCRIPTOR_HEAP_SPEC_VERSION`
- Extending [VkAccessFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html):

  - [VK\_ACCESS\_2\_RESOURCE\_HEAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SAMPLER\_HEAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- Extending [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html):

  - [VK\_BUFFER\_USAGE\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
- Extending [VkBufferUsageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html):

  - [VK\_BUFFER\_USAGE\_2\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_DESCRIPTOR\_HEAP\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkPipelineCreateFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html):

  - [VK\_PIPELINE\_CREATE\_2\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_HEAP\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COMMAND\_BUFFER\_INHERITANCE\_DESCRIPTOR\_HEAP\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_SET\_AND\_BINDING\_MAPPING\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_DESCRIPTOR\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_OPAQUE\_CAPTURE\_DATA\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DESCRIPTOR\_HEAP\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DESCRIPTOR\_HEAP\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PUSH\_DATA\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RESOURCE\_DESCRIPTOR\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SHADER\_DESCRIPTOR\_SET\_AND\_BINDING\_MAPPING\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TEXEL\_BUFFER\_DESCRIPTOR\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html) is supported:

- Extending [VkSpirvResourceTypeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html):

  - [VK\_SPIRV\_RESOURCE\_TYPE\_TENSOR\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DESCRIPTOR\_HEAP\_TENSOR\_PROPERTIES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkTensorCreateFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html):

  - [VK\_TENSOR\_CREATE\_DESCRIPTOR\_HEAP\_CAPTURE\_REPLAY\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateFlagBitsARM.html)

If [VK\_EXT\_custom\_border\_color](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_custom_border_color.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SAMPLER\_CUSTOM\_BORDER\_COLOR\_INDEX\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_generated_commands.html) is supported:

- Extending [VkIndirectCommandsTokenTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html):

  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html)
  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_SEQUENCE\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html)

If [VK\_EXT\_fragment\_density\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map.html) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SUBSAMPLED\_IMAGE\_FORMAT\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html) is supported:

- Extending [VkShaderCreateFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html):

  - [VK\_SHADER\_CREATE\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateFlagBitsEXT.html)

If [VK\_KHR\_ray\_tracing\_pipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_ray_tracing_pipeline.html) or [VK\_NV\_ray\_tracing](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_ray_tracing.html) is supported:

- Extending [VkDescriptorMappingSourceEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html):

  - [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_SHADER\_RECORD\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html)
  - [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_SHADER\_RECORD\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html)
  - [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_SHADER\_RECORD\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html)
- Extending [VkSpirvResourceTypeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html):

  - [VK\_SPIRV\_RESOURCE\_TYPE\_ACCELERATION\_STRUCTURE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html)

If [VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html) is supported:

- Extending [VkIndirectCommandsTokenTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html):

  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_INDIRECT\_COMMANDS\_LAYOUT\_PUSH\_DATA\_TOKEN\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
