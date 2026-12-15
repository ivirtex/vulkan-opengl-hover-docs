[**VkDescriptorMappingSourceDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceDataEXT.html) — Union descriptor mapping source information

The `VkDescriptorMappingSourceDataEXT` union is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef union VkDescriptorMappingSourceDataEXT {
    VkDescriptorMappingSourceConstantOffsetEXT constantOffset;
    VkDescriptorMappingSourcePushIndexEXT pushIndex;
    VkDescriptorMappingSourceIndirectIndexEXT indirectIndex;
    VkDescriptorMappingSourceIndirectIndexArrayEXT indirectIndexArray;
    VkDescriptorMappingSourceHeapDataEXT heapData;
    uint32_t pushDataOffset;
    uint32_t pushAddressOffset;
    VkDescriptorMappingSourceIndirectAddressEXT indirectAddress;
    VkDescriptorMappingSourceShaderRecordIndexEXT shaderRecordIndex;
    uint32_t shaderRecordDataOffset;
    uint32_t shaderRecordAddressOffset;
} VkDescriptorMappingSourceDataEXT;
```

## Members

- `constantOffset` is a [VkDescriptorMappingSourceConstantOffsetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceConstantOffsetEXT.html) structure specifying the mapping for resources at a constant byte offset into a heap.
- `pushIndex` is a [VkDescriptorMappingSourcePushIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourcePushIndexEXT.html) structure specifying the mapping for resources at an index into a heap sourced from push data.
- `indirectIndex` is a [VkDescriptorMappingSourceIndirectIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectIndexEXT.html) structure specifying the mapping for resources at an index into a heap sourced from an address in push data.
- `indirectIndexArray` is a [VkDescriptorMappingSourceIndirectIndexArrayEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectIndexArrayEXT.html) structure specifying the mapping for resources to an array of indices into a heap sourced from an address in push data.
- `heapData` is a [VkDescriptorMappingSourceHeapDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceHeapDataEXT.html) structure specifying an offset into heap data for a uniform buffer to map to.
- `pushDataOffset` is an offset into push data for a uniform buffer to map to.
- `pushAddressOffset` is an offset into push data storing an address for a resource to map to.
- `indirectAddress` is a [VkDescriptorMappingSourceIndirectAddressEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectAddressEXT.html) structure specifying an address in push data containing another address for a resource to map to.
- `shaderRecordIndex` is a [VkDescriptorMappingSourceShaderRecordIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceShaderRecordIndexEXT.html) structure specifying the mapping for resources at an index into a heap sourced from shader record data.
- `shaderRecordDataOffset` is an offset into shader record data for a uniform buffer to map to.
- `shaderRecordAddressOffset` is an offset into shader record data storing an address for a resource to map to.

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDescriptorMappingSourceConstantOffsetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceConstantOffsetEXT.html), [VkDescriptorMappingSourceHeapDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceHeapDataEXT.html), [VkDescriptorMappingSourceIndirectAddressEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectAddressEXT.html), [VkDescriptorMappingSourceIndirectIndexArrayEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectIndexArrayEXT.html), [VkDescriptorMappingSourceIndirectIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectIndexEXT.html), [VkDescriptorMappingSourcePushIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourcePushIndexEXT.html), [VkDescriptorMappingSourceShaderRecordIndexEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceShaderRecordIndexEXT.html), [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html)
