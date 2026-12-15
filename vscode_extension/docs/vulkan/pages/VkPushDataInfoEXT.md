[**VkPushDataInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html) — Structure specifying a push data update operation

The `VkPushDataInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap
typedef struct VkPushDataInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t offset;
    VkHostAddressRangeConstEXT data;
} VkPushDataInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `offset` is the start offset of the push data range to update, in units of bytes.
- `data` is the host address range containing the push data to update.

### Valid Usage

- The sum of `offset` and `data.size` **must** be less than or equal to [`maxPushDataSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxPushDataSize)
- `offset` **must** be a multiple of 4
- `data.size` **must** be a multiple of 4

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkHostAddressRangeConstEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostAddressRangeConstEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdPushDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDataEXT.html)
