[**VkWaylandSurfaceCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkWaylandSurfaceCreateInfoKHR.html) — Structure specifying parameters of a newly created Wayland surface object

The `VkWaylandSurfaceCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_wayland_surface
typedef struct VkWaylandSurfaceCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkWaylandSurfaceCreateFlagsKHR flags;
    struct wl_display* display;
    struct wl_surface* surface;
} VkWaylandSurfaceCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `display` and `surface` are pointers to the Wayland `wl_display` and `wl_surface` to associate the surface with.

### Valid Usage

- `display` **must** point to a valid Wayland `wl_display`
- `surface` **must** point to a valid Wayland `wl_surface`

## See Also

[VK\_KHR\_wayland\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_wayland_surface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkWaylandSurfaceCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkWaylandSurfaceCreateFlagsKHR.html), [vkCreateWaylandSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateWaylandSurfaceKHR.html)
