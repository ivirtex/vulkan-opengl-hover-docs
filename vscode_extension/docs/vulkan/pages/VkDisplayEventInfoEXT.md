[**VkDisplayEventInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayEventInfoEXT.html) — Describe a display event to create

The `VkDisplayEventInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_display_control
typedef struct VkDisplayEventInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDisplayEventTypeEXT displayEvent;
} VkDisplayEventInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `displayEvent` is a [VkDisplayEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayEventTypeEXT.html) specifying when the fence will be signaled.

## See Also

[VK\_EXT\_display\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html), [VkDisplayEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayEventTypeEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkRegisterDisplayEventEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkRegisterDisplayEventEXT.html)
