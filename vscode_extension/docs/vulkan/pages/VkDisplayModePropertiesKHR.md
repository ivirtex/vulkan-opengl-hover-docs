[**VkDisplayModePropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModePropertiesKHR.html) — Structure describing display mode properties

The `VkDisplayModePropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_display
typedef struct VkDisplayModePropertiesKHR {
    VkDisplayModeKHR displayMode;
    VkDisplayModeParametersKHR parameters;
} VkDisplayModePropertiesKHR;
```

## Members

- `displayMode` is a handle to the display mode described in this structure. This handle will be valid for the lifetime of the Vulkan instance.
- `parameters` is a [VkDisplayModeParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeParametersKHR.html) structure describing the display parameters associated with `displayMode`.

## See Also

[VK\_KHR\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_display.html), [VkDisplayModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeKHR.html), [VkDisplayModeParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeParametersKHR.html), [VkDisplayModeProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeProperties2KHR.html), [vkGetDisplayModePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDisplayModePropertiesKHR.html)
