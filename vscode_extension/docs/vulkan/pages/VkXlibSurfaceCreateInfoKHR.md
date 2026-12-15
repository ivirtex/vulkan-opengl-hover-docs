[**VkXlibSurfaceCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkXlibSurfaceCreateInfoKHR.html) — Structure specifying parameters of a newly created Xlib surface object

The `VkXlibSurfaceCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_xlib_surface
typedef struct VkXlibSurfaceCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkXlibSurfaceCreateFlagsKHR flags;
    Display* dpy;
    Window window;
} VkXlibSurfaceCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `dpy` is a pointer to an Xlib `Display` connection to the X server.
- `window` is an Xlib `Window` to associate the surface with.

### Valid Usage

- `dpy` **must** point to a valid Xlib `Display`
- `window` **must** be a valid Xlib `Window`

## See Also

[VK\_KHR\_xlib\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_xlib_surface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkXlibSurfaceCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkXlibSurfaceCreateFlagsKHR.html), [vkCreateXlibSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateXlibSurfaceKHR.html)
