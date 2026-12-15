[**VkCommandBufferInheritanceDescriptorHeapInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceDescriptorHeapInfoEXT.html) — Structure specifying command buffer inheritance information

If the `pNext` chain of [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html) includes a `VkCommandBufferInheritanceDescriptorHeapInfoEXT` structure, then that structure indicates that the secondary will use the same descriptor heaps as the primary command buffer.

The `VkCommandBufferInheritanceDescriptorHeapInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkCommandBufferInheritanceDescriptorHeapInfoEXT {
    VkStructureType sType;
    const void* pNext;
    const VkBindHeapInfoEXT* pSamplerHeapBindInfo;
    const VkBindHeapInfoEXT* pResourceHeapBindInfo;
} VkCommandBufferInheritanceDescriptorHeapInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pSamplerHeapBindInfo` specifies the [VkBindHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindHeapInfoEXT.html) of the sampler heap bound using [vkCmdBindSamplerHeapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindSamplerHeapEXT.html) in the primary. If this is `NULL`, it indicates that no sampler heap is bound.
- `pResourceHeapBindInfo` specifies the [VkBindHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindHeapInfoEXT.html) of the resource heap bound using [vkCmdBindResourceHeapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindResourceHeapEXT.html) in the primary. If this is `NULL`, it indicates that no resource heap is bound.

## Description

If this structure is not present, the behavior is as if `pSamplerHeapBindInfo` and `pResourceHeapBindInfo` were both `NULL`.

### Valid Usage

- If the [`descriptorHeap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorHeap) feature is not enabled, `pSamplerHeapBindInfo` **must** be `NULL`
- If the [`descriptorHeap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-descriptorHeap) feature is not enabled, `pResourceHeapBindInfo` **must** be `NULL`
- If `pSamplerHeapBindInfo` is not `NULL`, `pSamplerHeapBindInfo->heapRange` **must** be a device address range allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- If `pResourceHeapBindInfo` is not `NULL`, `pResourceHeapBindInfo->heapRange` **must** be a device address range allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkBindHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindHeapInfoEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
