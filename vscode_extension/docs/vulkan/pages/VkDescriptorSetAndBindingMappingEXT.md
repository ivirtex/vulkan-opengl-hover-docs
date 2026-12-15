[**VkDescriptorSetAndBindingMappingEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html) — Structure specifying mappings from a set of shader resources to a descriptor heap

The `VkDescriptorSetAndBindingMappingEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkDescriptorSetAndBindingMappingEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t descriptorSet;
    uint32_t firstBinding;
    uint32_t bindingCount;
    VkSpirvResourceTypeFlagsEXT resourceMask;
    VkDescriptorMappingSourceEXT source;
    VkDescriptorMappingSourceDataEXT sourceData;
} VkDescriptorSetAndBindingMappingEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `descriptorSet` is the value of `DescriptorSet` for resources that this mapping affects.
- `firstBinding` is the first value of `Binding` of resources that this mapping affects.
- `bindingCount` is the number of consecutive `Binding` values of resources that this mapping affects.
- `resourceMask` is a mask of [VkSpirvResourceTypeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagBitsEXT.html) values indicating which resource types are specified by this mapping.
- `source` is a [VkDescriptorMappingSourceEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) value specifying the method of mapping specified for the affected resources.
- `sourceData` is a [VkDescriptorMappingSourceDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceDataEXT.html) that provides the details of how each mapping is specified according to `source`.

## Description

Resources specified in a shader with a `DescriptorSet` decoration set to `descriptorSet`, a `Binding` decoration greater than or equal to `firstBinding` and less than the sum of `firstBinding` and `bindingCount`, and a resource type matching one of the bits in `resourceMask` will be mapped according to `source` and `sourceData`.

> Applications are free to overspecify bindings that are not present; allowing reuse of the same mapping structures with multiple shaders, even when those shaders only partially reuse those mappings. This includes things like setting binding counts higher than the number used in the shader, specifying bindings that are not present in the shader, and setting `resourceMask` to all possible resources that may be encountered.

If `source` selects an element of `sourceData` defined by a structure, the description of that structure defines how resources are mapped. Source mappings using a single base type are defined here.

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_CONSTANT\_OFFSET\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by heap data as specified by [`constantOffset`](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceConstantOffsetEXT.html).

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_PUSH\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by heap data as specified by [`pushIndex`](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourcePushIndexEXT.html).

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_INDIRECT\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by heap data as specified by [`indirectIndex`](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectIndexEXT.html).

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_INDIRECT\_INDEX\_ARRAY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by heap data as specified by [`indirectIndexArray`](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectIndexArrayEXT.html).

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_RESOURCE\_HEAP\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by heap data as specified by [`heapData`](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceHeapDataEXT.html).

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_PUSH\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by push data at a range from `pushDataOffset` to the size of the resource, allowing a uniform buffer to be backed by push data access push data. Accessing data in the uniform buffer at an offset of shaderOffset in the shader will access push data at an offset equal to

offset = shaderOffset + pushDataOffset.

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_PUSH\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by data pointed to by a device address in push data at an offset of `pushAddressOffset`. Accessing data via the mapped resource in the shader will access data backing the address specified in push data:

address = ((VkDeviceAddress\*)pPushData)\[pushAddressOffset/8]

where pPushData is the total set of push data specified by [vkCmdPushDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDataEXT.html). If the shader resource is an acceleration structure, the address **must** be a valid acceleration structure address.

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_INDIRECT\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by heap data as specified by [`indirectAddress`](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceIndirectAddressEXT.html).

> Accesses to resources using mappings to anything that is not a descriptor in a heap are not subject to robustness guarantees; resources for such mappings must not be accessed out of bounds.

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_HEAP\_WITH\_SHADER\_RECORD\_INDEX\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by heap data as specified by [`shaderRecordIndex`](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceShaderRecordIndexEXT.html).

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_SHADER\_RECORD\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by shader record data at a range from `shaderRecordDataOffset` to the size of the resource, allowing a uniform buffer to be used as a way to access shader record data. Accessing data in the uniform buffer at an offset shaderOffset in the shader will access shader record data at an offset equal to

offset = shaderOffset + shaderRecordDataOffset.

If `source` is [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_SHADER\_RECORD\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), the resource will be backed by data pointed to by a device address in the shader record at `shaderRecordAddressOffset`. Accessing data via the mapped resource in the shader will access data backing the address specified in shader record data:

address = ((VkDeviceAddress\*)pShaderRecordData)\[shaderRecordAddressOffset/8]

where pShaderRecordData is the memory associated with a given shader as its shader record. If the shader resource is an acceleration structure, the address **must** be a valid acceleration structure address.

> Accesses to resources using [VK\_DESCRIPTOR\_MAPPING\_SOURCE\_SHADER\_RECORD\_ADDRESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html) mappings are not subject to robustness guarantees; data must not be accessed outside of the allocated memory range.

Mappings must be declared for all variables with a `DescriptorSet` and `Binding` in the [shader resource interface](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#interfaces-resources).

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html#_description)

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDescriptorMappingSourceDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceDataEXT.html), [VkDescriptorMappingSourceEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceEXT.html), [VkShaderDescriptorSetAndBindingMappingInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderDescriptorSetAndBindingMappingInfoEXT.html), [VkSpirvResourceTypeFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSpirvResourceTypeFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
