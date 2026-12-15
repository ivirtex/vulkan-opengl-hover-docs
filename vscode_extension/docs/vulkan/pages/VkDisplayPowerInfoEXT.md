[**VkDisplayPowerInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerInfoEXT.html) — Describe the power state of a display

The `VkDisplayPowerInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_display_control
typedef struct VkDisplayPowerInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDisplayPowerStateEXT powerState;
} VkDisplayPowerInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `powerState` is a [VkDisplayPowerStateEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html) value specifying the new power state of the display.

## See Also

[VK\_EXT\_display\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html), [VkDisplayPowerStateEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkDisplayPowerControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkDisplayPowerControlEXT.html)
