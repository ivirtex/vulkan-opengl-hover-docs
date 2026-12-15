[**VkCopyMemoryToMicromapInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToMicromapInfoEXT.html) — Parameters for deserializing a micromap

The `VkCopyMemoryToMicromapInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_opacity_micromap
typedef struct VkCopyMemoryToMicromapInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDeviceOrHostAddressConstKHR src;
    VkMicromapEXT dst;
    VkCopyMicromapModeEXT mode;
} VkCopyMemoryToMicromapInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `src` is the device or host address of memory containing the source data for the copy.
- `dst` is the target micromap for the copy.
- `mode` is a [VkCopyMicromapModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) value specifying additional operations to perform during the copy.

### Valid Usage

- The source memory pointed to by `src` **must** contain data previously serialized using [vkCmdCopyMicromapToMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapToMemoryEXT.html)
- `mode` **must** be [VK\_COPY\_MICROMAP\_MODE\_DESERIALIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html)
- The data in `src` **must** have a format compatible with the destination physical device as returned by [vkGetDeviceMicromapCompatibilityEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceMicromapCompatibilityEXT.html)
- `dst` **must** have been created with a `size` greater than or equal to that used to serialize the data in `src`

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkCopyMicromapModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html), [VkDeviceOrHostAddressConstKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstKHR.html), [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyMemoryToMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToMicromapEXT.html), [vkCopyMemoryToMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToMicromapEXT.html)
