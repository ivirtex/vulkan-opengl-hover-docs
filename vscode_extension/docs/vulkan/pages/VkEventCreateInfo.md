[**VkEventCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateInfo.html) — Structure specifying parameters of a newly created event

The `VkEventCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkEventCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkEventCreateFlags flags;
} VkEventCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkEventCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlagBits.html) defining additional creation parameters.

### Valid Usage

- If the `pNext` chain includes a [VkExportMetalObjectCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectCreateInfoEXT.html) structure, its `exportObjectType` member **must** be [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_SHARED\_EVENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkEventCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateEvent.html)
