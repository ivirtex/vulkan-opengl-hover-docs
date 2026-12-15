[**VkSpirvResourceTypeFlagBitsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) — Bitmask specifying different SPIR-V resource declarations

Bits which **can** be set in [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html)::`resourceMask`, are:

```c
// Provided by VK_EXT_descriptor_heap
typedef enum VkSpirvResourceTypeFlagBitsEXT {
    VK_SPIRV_RESOURCE_TYPE_ALL_EXT = 0x7FFFFFFF,
    VK_SPIRV_RESOURCE_TYPE_SAMPLER_BIT_EXT = 0x00000001,
    VK_SPIRV_RESOURCE_TYPE_SAMPLED_IMAGE_BIT_EXT = 0x00000002,
    VK_SPIRV_RESOURCE_TYPE_READ_ONLY_IMAGE_BIT_EXT = 0x00000004,
    VK_SPIRV_RESOURCE_TYPE_READ_WRITE_IMAGE_BIT_EXT = 0x00000008,
    VK_SPIRV_RESOURCE_TYPE_COMBINED_SAMPLED_IMAGE_BIT_EXT = 0x00000010,
    VK_SPIRV_RESOURCE_TYPE_UNIFORM_BUFFER_BIT_EXT = 0x00000020,
    VK_SPIRV_RESOURCE_TYPE_READ_ONLY_STORAGE_BUFFER_BIT_EXT = 0x00000040,
    VK_SPIRV_RESOURCE_TYPE_READ_WRITE_STORAGE_BUFFER_BIT_EXT = 0x00000080,
  // Provided by VK_EXT_descriptor_heap with VK_KHR_ray_tracing_pipeline or VK_NV_ray_tracing
    VK_SPIRV_RESOURCE_TYPE_ACCELERATION_STRUCTURE_BIT_EXT = 0x00000100,
  // Provided by VK_EXT_descriptor_heap with VK_ARM_tensors
    VK_SPIRV_RESOURCE_TYPE_TENSOR_BIT_ARM = 0x00000200,
} VkSpirvResourceTypeFlagBitsEXT;
```

## Description

- [VK\_SPIRV\_RESOURCE\_TYPE\_ALL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies that all resource declarations are included.
- [VK\_SPIRV\_RESOURCE\_TYPE\_SAMPLER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeSampler` variables.
- [VK\_SPIRV\_RESOURCE\_TYPE\_SAMPLED\_IMAGE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeImage` variables with a `Sampled` parameter of 1.
- [VK\_SPIRV\_RESOURCE\_TYPE\_READ\_ONLY\_IMAGE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeImage` variables with a `Sampled` parameter of 2 and decorated with `NonWritable`.
- [VK\_SPIRV\_RESOURCE\_TYPE\_READ\_WRITE\_IMAGE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeImage` variables with a `Sampled` parameter of 2 and not decorated with `NonWritable`.
- [VK\_SPIRV\_RESOURCE\_TYPE\_COMBINED\_SAMPLED\_IMAGE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeSampledImage` variables.
- [VK\_SPIRV\_RESOURCE\_TYPE\_UNIFORM\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeStruct` variables in the `Uniform` storage class decorated with `Block`.
- [VK\_SPIRV\_RESOURCE\_TYPE\_READ\_ONLY\_STORAGE\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeStruct` variables either in the `StorageBuffer` storage class decorated with `Block` or in the `Uniform` storage class decorated with `BufferBlock`, and decorated with `NonWritable`.
- [VK\_SPIRV\_RESOURCE\_TYPE\_READ\_WRITE\_STORAGE\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeStruct` variables either in the `StorageBuffer` storage class decorated with `Block` or in the `Uniform` storage class decorated with `BufferBlock`, but not decorated with `NonWritable`.
- [VK\_SPIRV\_RESOURCE\_TYPE\_ACCELERATION\_STRUCTURE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeAccelerationStructureKHR` variables.
- [VK\_SPIRV\_RESOURCE\_TYPE\_TENSOR\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) specifies `OpTypeTensorARM` variables.

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkSpirvResourceTypeFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagsEXT.html)
