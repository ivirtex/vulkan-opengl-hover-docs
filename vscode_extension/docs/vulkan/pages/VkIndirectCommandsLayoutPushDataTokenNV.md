[**VkIndirectCommandsLayoutPushDataTokenNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutPushDataTokenNV.html) — Struct specifying the details of an indirect push data command layout token

The `VkIndirectCommandsLayoutPushDataTokenNV` structure specifies details to the function arguments that need to be known at layout creation time:

```c
// Provided by VK_EXT_descriptor_heap with VK_NV_device_generated_commands
typedef struct VkIndirectCommandsLayoutPushDataTokenNV {
    VkStructureType sType;
    const void* pNext;
    uint32_t pushDataOffset;
    uint32_t pushDataSize;
} VkIndirectCommandsLayoutPushDataTokenNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pushDataOffset` is the offset used for the push data command.
- `pushDataSize` is the size used for the push data command.

## Description

If this structure is in the `pNext` chain of [VkIndirectCommandsLayoutTokenNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenNV.html), and [VkIndirectCommandsLayoutTokenNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenNV.html)::`tokenType` is set to [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html), this structure defines a push data command layout token.

If this structure is not provided, it is equivalent to setting `pushDataOffset` and `pushDataSize` to 0.

### Valid Usage

- The sum of `pushDataOffset` and `pushDataSize` **must** be less than or equal to [`maxPushDataSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxPushDataSize)
- `pushDataOffset` **must** be a multiple of 4
- `pushDataSize` **must** be a multiple of 4

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VK\_NV\_device\_generated\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
