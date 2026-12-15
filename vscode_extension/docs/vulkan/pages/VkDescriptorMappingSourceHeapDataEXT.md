[**VkDescriptorMappingSourceHeapDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceHeapDataEXT.html) — Structure specifying mapping a uniform buffer to heap data

The `VkDescriptorMappingSourceHeapDataEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkDescriptorMappingSourceHeapDataEXT {
    uint32_t heapOffset;
    uint32_t pushOffset;
} VkDescriptorMappingSourceHeapDataEXT;
```

## Members

- `heapOffset` is a constant byte offset added to the heap address for the mapped buffer.
- `pushOffset` is an index into push data where an additional offset into the heap for the mapped resource will be retrieved.

## Description

Uniform buffers using this mapping will be backed directly by data in the heap. Accessing data in the uniform buffer at an offset of shaderOffset in the shader will access heap data at an offset equal to

offset = shaderOffset + heapOffset + ((uint32\_t\*)pPushData)\[pushOffset/4]

where pPushData is the total set of push data specified by [vkCmdPushDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDataEXT.html). Shader reads through the heap mapped in this way are performed according to the mapped resource.

### Valid Usage

- `heapOffset` **must** be a multiple of [`minUniformBufferOffsetAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-minUniformBufferOffsetAlignment)
- `pushOffset` **must** be a multiple of 4
- `pushOffset` **must** be less than or equal to `maxPushDataSize` - 4

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkDescriptorMappingSourceDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorMappingSourceDataEXT.html)
