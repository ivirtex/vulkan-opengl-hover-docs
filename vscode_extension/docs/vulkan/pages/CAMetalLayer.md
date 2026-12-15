[**CAMetalLayer**](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html) — CoreAnimation native layer type for Metal

To remove an unnecessary compile time dependency, an incomplete type definition of [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html) is provided in the Vulkan headers:

```c
// Provided by VK_EXT_metal_surface
#ifdef __OBJC__
@class CAMetalLayer;
#else
typedef void CAMetalLayer;
#endif
```

## Description

The actual [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html) type is defined in the QuartzCore framework.

## See Also

[VK\_EXT\_metal\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_surface.html)
