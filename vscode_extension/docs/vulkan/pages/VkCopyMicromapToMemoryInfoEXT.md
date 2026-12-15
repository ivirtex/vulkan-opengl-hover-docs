[**VkCopyMicromapToMemoryInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapToMemoryInfoEXT.html) — Parameters for serializing a micromap

```c
// Provided by VK_EXT_opacity_micromap
typedef struct VkCopyMicromapToMemoryInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkMicromapEXT src;
    VkDeviceOrHostAddressKHR dst;
    VkCopyMicromapModeEXT mode;
} VkCopyMicromapToMemoryInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `src` is the source micromap for the copy.
- `dst` is the device or host address of memory which is the target for the copy.
- `mode` is a [VkCopyMicromapModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) value specifying additional operations to perform during the copy.

### Valid Usage

- The source micromap `src` **must** have been constructed prior to the execution of this command
- The memory pointed to by `dst` **must** be at least as large as the serialization size of `src`, as reported by [vkWriteMicromapsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteMicromapsPropertiesEXT.html) or [vkCmdWriteMicromapsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteMicromapsPropertiesEXT.html) with a query type of [VK\_QUERY\_TYPE\_MICROMAP\_SERIALIZATION\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html)
- `mode` **must** be [VK\_COPY\_MICROMAP\_MODE\_SERIALIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html)

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkCopyMicromapModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html), [VkDeviceOrHostAddressKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressKHR.html), [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyMicromapToMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapToMemoryEXT.html), [vkCopyMicromapToMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMicromapToMemoryEXT.html)
