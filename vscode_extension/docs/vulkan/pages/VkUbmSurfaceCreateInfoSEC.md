[**VkUbmSurfaceCreateInfoSEC**](https://docs.vulkan.org/refpages/latest/refpages/source/VkUbmSurfaceCreateInfoSEC.html) — Structure specifying parameters of a newly created UBM surface object

The `VkUbmSurfaceCreateInfoSEC` structure is defined as:

```c
// Provided by VK_SEC_ubm_surface
typedef struct VkUbmSurfaceCreateInfoSEC {
    VkStructureType sType;
    const void* pNext;
    VkUbmSurfaceCreateFlagsSEC flags;
    struct ubm_device* device;
    struct ubm_surface* surface;
} VkUbmSurfaceCreateInfoSEC;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `device` is a pointer to a `ubm_device` to associate the surface with.
- `surface` is a pointer to a `ubm_surface` to associate the surface with.

### Valid Usage

- `device` **must** point to a valid UBM `ubm_device`
- `surface` **must** point to a valid UBM `ubm_surface`

## See Also

[VK\_SEC\_ubm\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SEC_ubm_surface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkUbmSurfaceCreateFlagsSEC](https://docs.vulkan.org/refpages/latest/refpages/source/VkUbmSurfaceCreateFlagsSEC.html), [vkCreateUbmSurfaceSEC](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateUbmSurfaceSEC.html)
