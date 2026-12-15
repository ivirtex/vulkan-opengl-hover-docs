[**VkCopyMicromapInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapInfoEXT.html) — Parameters for copying a micromap

The `VkCopyMicromapInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_opacity_micromap
typedef struct VkCopyMicromapInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkMicromapEXT src;
    VkMicromapEXT dst;
    VkCopyMicromapModeEXT mode;
} VkCopyMicromapInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `src` is the source micromap for the copy.
- `dst` is the target micromap for the copy.
- `mode` is a [VkCopyMicromapModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) value specifying additional operations to perform during the copy.

### Valid Usage

- `mode` **must** be [VK\_COPY\_MICROMAP\_MODE\_COMPACT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html) or [VK\_COPY\_MICROMAP\_MODE\_CLONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html)
- If `mode` is [VK\_COPY\_MICROMAP\_MODE\_COMPACT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html), `src` **must** have been constructed with [VK\_BUILD\_MICROMAP\_ALLOW\_COMPACTION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuildMicromapFlagBitsEXT.html) in the build

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkCopyMicromapModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMicromapModeEXT.html), [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMicromapEXT.html), [vkCopyMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMicromapEXT.html)
