[**VkSurfaceCreateInfoOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCreateInfoOHOS.html) — The parameters for surface creation on Open Harmony OS platform

The `VkSurfaceCreateInfoOHOS` structure is defined as:

```c
// Provided by VK_OHOS_surface
typedef struct VkSurfaceCreateInfoOHOS {
    VkStructureType sType;
    const void* pNext;
    VkSurfaceCreateFlagsOHOS flags;
    OHNativeWindow* window;
} VkSurfaceCreateInfoOHOS;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `window` is a pointer to a [OHNativeWindow](https://docs.vulkan.org/refpages/latest/refpages/source/OHNativeWindow.html) to associate the surface with.

## See Also

[VK\_OHOS\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_surface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSurfaceCreateFlagsOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCreateFlagsOHOS.html), [vkCreateSurfaceOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSurfaceOHOS.html)
