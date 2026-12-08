import { useMemo, useState, useEffect } from "react"
import { useNavigate } from "react-router-dom"
import { motion } from "framer-motion"
import { Wallet, Package, Cylinder, AlertTriangle, Loader2, Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
import { DashboardHeader } from "@/components/dashboard/DashboardHeader"
import { MetricCard } from "@/components/dashboard/MetricCard"
import { MonthComparisonCard } from "@/components/dashboard/MonthComparisonCard"
import { ProductsTable } from "@/components/dashboard/ProductsTable"
import { InsightsCard } from "@/components/dashboard/InsightsCard"
import { LedgerInvestigatorCard } from "@/components/dashboard/LedgerInvestigatorCard"
import { AnimatedNumber } from "@/components/AnimatedNumber"
import { nairaFmt } from "@/components/dashboard/format"
import { useAppShell } from "@/components/layout/appShell"
import { useLedger } from "@/hooks/useLedger"
import { useAuth } from "@/hooks/useAuth"
import { useToast } from "@/hooks/useToast"
import { clearPrefetchCache } from "@/hooks/usePrefetch"
import { api, errorMessage } from "@/lib/api"
import type { ApiHistoryDaySummary, MonthlyComparison } from "@/lib/types"

export default function DashboardPage() {
  const { openMobileNav } = useAppShell()
  const { user } = useAuth()
  const { rows, loading, error, lastUpdated, isDayClosed, refresh, closeDay } = useLedger()
  const { toast } = useToast()
  const [closeOpen, setCloseOpen] = useState(false)
  const [closing, setClosing] = useState(false)
  const navigate = useNavigate()
  const [monthlyComparison, setMonthlyComparison] = useState<MonthlyComparison | null>(null)
  const [recentDays, setRecentDays] = useState<ApiHistoryDaySummary[]>([])
  const isStaff = user?.role === "staff"

  useEffect(() => {
    if (error) toast(error)
  }, [error, toast])

  useEffect(() => {
    if (isStaff) return
    let cancelled = false
    void (async () => {
      try {
        const [mc, days] = await Promise.all([
          api<MonthlyComparison>("/api/analytics/monthly-comparison"),
          api<ApiHistoryDaySummary[]>("/api/history?limit=7"),
        ])
        if (!cancelled) {
          setMonthlyComparison(mc)
          setRecentDays(days ?? [])
        }
      } catch {
        // non-critical
      }
    })()
    return () => { cancelled = true }
  }, [isStaff])

  const totalRevenue = rows.reduce((s, r) => s + (r.amount ?? 0), 0)
  const totalUnits = rows.reduce((s, r) => s + (r.sales ?? 0), 0)
  const topProduct = rows.reduce(
    (top, r) => ((r.amount ?? 0) > (top?.amount ?? 0) ? r : top),
    rows[0],
  )
  const lowStockCount = rows.filter((r) => r.isLowStock).length

  async function handleRefresh() {
    await refresh()
    if (isStaff) return
    try {
      const [mc, days] = await Promise.all([
        api<MonthlyComparison>("/api/analytics/monthly-comparison"),
        api<ApiHistoryDaySummary[]>("/api/history?limit=7"),
      ])
      setMonthlyComparison(mc)
      setRecentDays(days ?? [])
    } catch {
      // non-critical
    }
  }

  async function confirmCloseDay() {
    setClosing(true)
    try {
      await closeDay()
      setCloseOpen(false)
      toast("Day closed successfully", "success")
      clearPrefetchCache()
      window.dispatchEvent(new CustomEvent("day-closed"))
    } catch (err) {
      toast(
        errorMessage(
          err,
          "Unable to close the business day. Bad network connection — please check your internet and reload.",
        ),
      )
    } finally {
      setClosing(false)
    }
  }

  const barData = rows
    .filter((r) => (r.amount ?? 0) > 0)
    .sort((a, b) => (b.amount ?? 0) - (a.amount ?? 0))
    .map((r) => ({ name: r.name, Amount: Math.round(r.amount ?? 0) }))

  const pieData = rows
    .filter((r) => (r.amount ?? 0) > 0)
    .map((r) => ({ name: r.name, value: Math.round(r.amount ?? 0) }))

  const lineData = useMemo(() => {
    if (recentDays.length === 0) {
      return [
        { date: "Start", Revenue: 0 },
        { date: "Today", Revenue: Math.round(totalRevenue) },
      ]
    }
    const past = [...recentDays].reverse().map((d) => {
      const parts = d.date.split("-")
      const label = parts.length === 3 ? `${parts[1]}/${parts[2]}` : d.date
      return {
        date: label,
        Revenue: Math.round(d.total_revenue),
      }
    })
    return [...past, { date: "Today", Revenue: Math.round(totalRevenue) }]
  }, [recentDays, totalRevenue])

  const revenueSpark = useMemo(() => {
    const past = recentDays.map((d) => d.total_revenue)
    const all = [...past, totalRevenue]
    const max = Math.max(...all, 1)
    return all.map((v) => Math.round((v / max) * 100) / 100)
  }, [recentDays, totalRevenue])

  const isOwner = user?.role === "owner"

  if (loading) {
    return (
      <div className="flex min-h-[50svh] items-center justify-center">
        <Loader2
          className="size-6 animate-spin text-muted-foreground"
          aria-label="Loading ledger"
        />
      </div>
    )
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -12 }}
      transition={{ duration: 0.3 }}
      className="mx-auto p-[5%] px-4 py-6 sm:px-6 sm:py-8 lg:px-8"
    >
      <DashboardHeader
        lastUpdated={lastUpdated}
        closeOpen={closeOpen}
        onCloseOpenChange={setCloseOpen}
        onConfirmClose={() => void confirmCloseDay()}
        onRefresh={() => void handleRefresh()}
        onMenuClick={openMobileNav}
        hideCloseButton={isStaff}
        isDayClosed={isDayClosed}
      />

      {closing && (
        <p className="mb-4 text-sm text-muted-foreground">Closing day…</p>
      )}

      <div className="mb-8 flex flex-col gap-4 sm:grid sm:grid-cols-4 sm:gap-5">
        {!isStaff && (
          <MetricCard
            label="Today's revenue"
            value={<AnimatedNumber value={totalRevenue} format={nairaFmt} />}
            icon={Wallet}
            accent
            trend={totalRevenue > 0 ? "From closed counts" : "No sales yet"}
            sparkline={revenueSpark}
          />
        )}
        <MetricCard
          label="Units sold"
          value={<AnimatedNumber value={totalUnits} format={(n) => String(Math.round(n))} />}
          icon={Package}
        />
        {!isStaff && (
          <MetricCard
            label="Top product"
            value={topProduct?.amount ? topProduct.name : "—"}
            icon={Cylinder}
            small
          />
        )}
        <MetricCard
          label="Low stock"
          value={lowStockCount > 0 ? String(lowStockCount) : "All stocked"}
          icon={AlertTriangle}
          accent={lowStockCount > 0}
          trend={lowStockCount > 0 ? "Products need attention" : undefined}
          onClick={() => navigate("/app/products?filter=low-stock")}
        />
      </div>

      {!isStaff && monthlyComparison && (
        <div className="mb-6">
          <MonthComparisonCard data={monthlyComparison} />
        </div>
      )}

      {isOwner && <LedgerInvestigatorCard />}

      {!isStaff && rows.length === 0 && (
        <div className="mb-6 rounded-xl border border-primary/20 bg-primary/5 p-6 sm:flex sm:items-center sm:justify-between">
          <div>
            <h3 className="text-base font-semibold text-foreground">Welcome to your Ifesquare Ledger!</h3>
            <p className="mt-1 text-sm text-muted-foreground">
              You don&apos;t have any products in today&apos;s inventory yet. Add your products or import a CSV catalog to start recording today&apos;s counts.
            </p>
          </div>
          <div className="mt-4 sm:mt-0 sm:ml-6 flex items-center gap-3 shrink-0">
            <Button onClick={() => navigate("/app/products")} className="h-9">
              <Plus className="mr-1.5 size-4" />
              Add Products
            </Button>
          </div>
        </div>
      )}

      <ProductsTable rows={rows} hideFinancials={isStaff} />

      {!isStaff && (
        <InsightsCard
          barData={barData}
          pieData={pieData}
          lineData={lineData}
          totalRevenue={totalRevenue}
          totalUnits={totalUnits}
        />
      )}
    </motion.div>
  )
}
