[**VkXcbSurfaceCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkXcbSurfaceCreateInfoKHR.html) — Structure specifying parameters of a newly created Xcb surface object

The `VkXcbSurfaceCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_xcb_surface
typedef struct VkXcbSurfaceCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkXcbSurfaceCreateFlagsKHR flags;
    xcb_connection_t* connection;
    xcb_window_t window;
} VkXcbSurfaceCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `connection` is a pointer to an `xcb_connection_t` to the X server.
- `window` is the `xcb_window_t` for the X11 window to associate the surface with.

### Valid Usage

- `connection` **must** point to a valid X11 `xcb_connection_t`
- `window` **must** be a valid X11 `xcb_window_t`

## See Also

[VK\_KHR\_xcb\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_xcb_surface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkXcbSurfaceCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkXcbSurfaceCreateFlagsKHR.html), [vkCreateXcbSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateXcbSurfaceKHR.html)
