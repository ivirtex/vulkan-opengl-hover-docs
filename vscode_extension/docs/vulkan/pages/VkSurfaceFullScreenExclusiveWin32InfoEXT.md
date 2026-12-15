[**VkSurfaceFullScreenExclusiveWin32InfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFullScreenExclusiveWin32InfoEXT.html) — Structure specifying additional creation parameters specific to Win32 full-screen exclusive mode

The `VkSurfaceFullScreenExclusiveWin32InfoEXT` structure is defined as:

```c
// Provided by VK_KHR_win32_surface with VK_EXT_full_screen_exclusive
typedef struct VkSurfaceFullScreenExclusiveWin32InfoEXT {
    VkStructureType sType;
    const void* pNext;
    HMONITOR hmonitor;
} VkSurfaceFullScreenExclusiveWin32InfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `hmonitor` is the Win32 `HMONITOR` handle identifying the display to create the surface with.

## Description

> If `hmonitor` is invalidated (e.g. the monitor is unplugged) during the lifetime of a swapchain created with this structure, operations on that swapchain will return [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

> It is the responsibility of the application to change the display settings of the targeted Win32 display using the appropriate platform APIs. Such changes **may** alter the surface capabilities reported for the created surface.

### Valid Usage

- `hmonitor` **must** be a valid `HMONITOR`

## See Also

[VK\_EXT\_full\_screen\_exclusive](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_full_screen_exclusive.html), [VK\_KHR\_win32\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_win32_surface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
