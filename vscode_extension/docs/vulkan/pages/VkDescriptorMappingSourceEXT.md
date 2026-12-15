[**VkDescriptorMappingSourceEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) — Specifies the mapping source for a shader binding

The possible mapping sources for a shader binding are:

```c
// Provided by VK_EXT_descriptor_heap
typedef enum VkDescriptorMappingSourceEXT {
    VK_DESCRIPTOR_MAPPING_SOURCE_HEAP_WITH_CONSTANT_OFFSET_EXT = 0,
    VK_DESCRIPTOR_MAPPING_SOURCE_HEAP_WITH_PUSH_INDEX_EXT = 1,
    VK_DESCRIPTOR_MAPPING_SOURCE_HEAP_WITH_INDIRECT_INDEX_EXT = 2,
    VK_DESCRIPTOR_MAPPING_SOURCE_HEAP_WITH_INDIRECT_INDEX_ARRAY_EXT = 3,
    VK_DESCRIPTOR_MAPPING_SOURCE_RESOURCE_HEAP_DATA_EXT = 4,
    VK_DESCRIPTOR_MAPPING_SOURCE_PUSH_DATA_EXT = 5,
    VK_DESCRIPTOR_MAPPING_SOURCE_PUSH_ADDRESS_EXT = 6,
    VK_DESCRIPTOR_MAPPING_SOURCE_INDIRECT_ADDRESS_EXT = 7,
  // Provided by VK_EXT_descriptor_heap with VK_KHR_ray_tracing_pipeline or VK_NV_ray_tracing
    VK_DESCRIPTOR_MAPPING_SOURCE_HEAP_WITH_SHADER_RECORD_INDEX_EXT = 8,
  // Provided by VK_EXT_descriptor_heap with VK_KHR_ray_tracing_pipeline or VK_NV_ray_tracing
    VK_DESCRIPTOR_MAPPING_SOURCE_SHADER_RECORD_DATA_EXT = 9,
  // Provided by VK_EXT_descriptor_heap with VK_KHR_ray_tracing_pipeline or VK_NV_ray_tracing
    VK_DESCRIPTOR_MAPPING_SOURCE_SHADER_RECORD_ADDRESS_EXT = 10,
} VkDescriptorMappingSourceEXT;
```

## Description

- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_CONSTANT\_OFFSET\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by a descriptor from the heap at a constant index.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_PUSH\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by a descriptor from the heap at an index sourced from push data, added to a constant index.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_INDIRECT\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by a descriptor from the heap at an index sourced from an address in push data, added to a constant index. If the mapping is an array, the array will be mapped to a base offset in indirect memory, and subsequent elements are mapped as offsets to that base.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_INDIRECT\_INDEX\_ARRAY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by a descriptor from the heap at an index sourced from an address in push data, added to a constant index. If the mapping is an array, each array element will be mapped to a separate index in indirect memory.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_RESOURCE\_HEAP\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by heap data directly.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_PUSH\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by push data directly.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_PUSH\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by an address in push data.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_INDIRECT\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by an address sourced via another address in push data.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_SHADER\_RECORD\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by a descriptor from the heap at an index sourced from shader record data, added to a constant index.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_SHADER\_RECORD\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by shader record data directly.
- [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_SHADER\_RECORD\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) specifies that the resource will be backed by an address in shader record data.

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html)
