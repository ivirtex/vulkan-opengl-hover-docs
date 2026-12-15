[**VkScreenSurfaceCreateInfoQNX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkScreenSurfaceCreateInfoQNX.html) — Structure specifying parameters of a newly created QNX Screen surface object

The `VkScreenSurfaceCreateInfoQNX` structure is defined as:

```c
// Provided by VK_QNX_screen_surface
typedef struct VkScreenSurfaceCreateInfoQNX {
    VkStructureType sType;
    const void* pNext;
    VkScreenSurfaceCreateFlagsQNX flags;
    struct _screen_context* context;
    struct _screen_window* window;
} VkScreenSurfaceCreateInfoQNX;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `context` and `window` are QNX Screen `context` and `window` to associate the surface with.

### Valid Usage

- `context` **must** point to a valid QNX Screen `struct` \_screen\_context
- `window` **must** point to a valid QNX Screen `struct` \_screen\_window

## See Also

[VK\_QNX\_screen\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QNX_screen_surface.html), [VkScreenSurfaceCreateFlagsQNX](https://docs.vulkan.org/refpages/latest/refpages/source/VkScreenSurfaceCreateFlagsQNX.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateScreenSurfaceQNX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateScreenSurfaceQNX.html)
