[**VkWin32SurfaceCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkWin32SurfaceCreateInfoKHR.html) — Structure specifying parameters of a newly created Win32 surface object

The `VkWin32SurfaceCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_win32_surface
typedef struct VkWin32SurfaceCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkWin32SurfaceCreateFlagsKHR flags;
    HINSTANCE hinstance;
    HWND hwnd;
} VkWin32SurfaceCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `hinstance` is the Win32 `HINSTANCE` for the window to associate the surface with.
- `hwnd` is the Win32 `HWND` for the window to associate the surface with.

### Valid Usage

- `hinstance` **must** be a valid Win32 `HINSTANCE`
- `hwnd` **must** be a valid Win32 `HWND`

## See Also

[VK\_KHR\_win32\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_win32_surface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkWin32SurfaceCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkWin32SurfaceCreateFlagsKHR.html), [vkCreateWin32SurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateWin32SurfaceKHR.html)
