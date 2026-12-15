[**VkViSurfaceCreateInfoNN**](https://docs.vulkan.org/refpages/latest/refpages/source/VkViSurfaceCreateInfoNN.html) — Structure specifying parameters of a newly created VI surface object

The `VkViSurfaceCreateInfoNN` structure is defined as:

```c
// Provided by VK_NN_vi_surface
typedef struct VkViSurfaceCreateInfoNN {
    VkStructureType sType;
    const void* pNext;
    VkViSurfaceCreateFlagsNN flags;
    void* window;
} VkViSurfaceCreateInfoNN;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `window` is the `nn`::`vi`::`NativeWindowHandle` for the `nn`::`vi`::`Layer` with which to associate the surface.

### Valid Usage

- `window` **must** be a valid `nn`::`vi`::`NativeWindowHandle`

## See Also

[VK\_NN\_vi\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NN_vi_surface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkViSurfaceCreateFlagsNN](https://docs.vulkan.org/refpages/latest/refpages/source/VkViSurfaceCreateFlagsNN.html), [vkCreateViSurfaceNN](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateViSurfaceNN.html)
