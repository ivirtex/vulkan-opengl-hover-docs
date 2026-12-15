[**VkConformanceVersion**](https://docs.vulkan.org/refpages/latest/refpages/source/VkConformanceVersion.html) — Structure containing the conformance test suite version the implementation is compliant with

The conformance test suite version an implementation is compliant with is described with the `VkConformanceVersion` structure:

```c
// Provided by VK_VERSION_1_2
typedef struct VkConformanceVersion {
    uint8_t major;
    uint8_t minor;
    uint8_t subminor;
    uint8_t patch;
} VkConformanceVersion;
```

```c
// Provided by VK_KHR_driver_properties
// Equivalent to VkConformanceVersion
typedef VkConformanceVersion VkConformanceVersionKHR;
```

## Members

- `major` is the major version number of the conformance test suite.
- `minor` is the minor version number of the conformance test suite.
- `subminor` is the subminor version number of the conformance test suite.
- `patch` is the patch version number of the conformance test suite.

## See Also

[VK\_KHR\_driver\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_driver_properties.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkPhysicalDeviceDriverProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDriverProperties.html), [VkPhysicalDeviceVulkan12Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Properties.html)
