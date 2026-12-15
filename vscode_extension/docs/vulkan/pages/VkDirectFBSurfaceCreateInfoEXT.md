[**VkDirectFBSurfaceCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectFBSurfaceCreateInfoEXT.html) — Structure specifying parameters of a newly created DirectFB surface object

The `VkDirectFBSurfaceCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_directfb_surface
typedef struct VkDirectFBSurfaceCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDirectFBSurfaceCreateFlagsEXT flags;
    IDirectFB* dfb;
    IDirectFBSurface* surface;
} VkDirectFBSurfaceCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `dfb` is a pointer to the `IDirectFB` main interface of DirectFB.
- `surface` is a pointer to a `IDirectFBSurface` surface interface.

### Valid Usage

- `dfb` **must** point to a valid DirectFB `IDirectFB`
- `surface` **must** point to a valid DirectFB `IDirectFBSurface`

## See Also

[VK\_EXT\_directfb\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_directfb_surface.html), [VkDirectFBSurfaceCreateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDirectFBSurfaceCreateFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateDirectFBSurfaceEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDirectFBSurfaceEXT.html)
