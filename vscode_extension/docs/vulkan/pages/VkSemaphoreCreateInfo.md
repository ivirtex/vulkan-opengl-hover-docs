[**VkSemaphoreCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html) — Structure specifying parameters of a newly created semaphore

The `VkSemaphoreCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkSemaphoreCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkSemaphoreCreateFlags flags;
} VkSemaphoreCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.

### Valid Usage

- If the `pNext` chain includes a [VkExportMetalObjectCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectCreateInfoEXT.html) structure, its `exportObjectType` member **must** be [VK\_EXPORT\_METAL\_OBJECT\_TYPE\_METAL\_SHARED\_EVENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalObjectTypeFlagBitsEXT.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkSemaphoreCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSemaphore.html)
