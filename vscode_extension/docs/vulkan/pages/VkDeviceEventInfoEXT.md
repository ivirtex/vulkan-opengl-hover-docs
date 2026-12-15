[**VkDeviceEventInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventInfoEXT.html) — Describe a device event to create

The `VkDeviceEventInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_display_control
typedef struct VkDeviceEventInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDeviceEventTypeEXT deviceEvent;
} VkDeviceEventInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `deviceEvent` is a [VkDeviceEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventTypeEXT.html) value specifying when the fence will be signaled.

## See Also

[VK\_EXT\_display\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html), [VkDeviceEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventTypeEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkRegisterDeviceEventEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkRegisterDeviceEventEXT.html)
